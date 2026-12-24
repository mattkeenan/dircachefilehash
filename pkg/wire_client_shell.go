package dircachefilehash

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// shellClient is the ssh+shell WireDriver: every RPC spawns a fresh ssh
// subprocess running a POSIX-shell pipeline on the remote. ScanMetadata
// invokes `find -printf`; HashFiles invokes `<algo>sum`. No
// dcfh binary is required on the far side, so this mode works against
// locked-down hosts at the cost of one ssh-spawn per call.
//
// Connection reuse is expected to come from the invoker's ssh config
// (ControlMaster=auto, ControlPath=...) — see docs/ssh-shell-mode.md.
// We don't bake it into argv because every invoker already tunes it.
type shellClient struct {
	uri    RepoURI
	runner shellRunner
}

// shellRunner executes a POSIX-sh pipeline on the remote and returns
// its stdout. Production uses sshShellRunner; tests inject a local
// runner that execs `sh -c` so the parser and command-builder logic
// can be exercised without ssh. stderr gets what the pipeline writes there. If
// it is nil, the end of that is in the *exec.ExitError of a failed run.
type shellRunner func(ctx context.Context, pipeline string, stderr io.Writer) ([]byte, error)

func newShellClient(uri RepoURI) *shellClient {
	return &shellClient{uri: uri, runner: sshShellRunner(uri)}
}

// sshShellRunner builds a shellRunner that pipes the pipeline to ssh as
// a single remote-command argv — sshd re-wraps it in the remote login
// shell's -c, so the pipeline executes verbatim. Only stdout is returned for
// parsing.
func sshShellRunner(uri RepoURI) shellRunner {
	return func(ctx context.Context, pipeline string, stderr io.Writer) ([]byte, error) {
		argv, err := sshCommand(uri, []string{pipeline})
		if err != nil {
			return nil, err
		}
		cmd := exec.CommandContext(ctx, "ssh", argv...) //nolint:gosec // G204: fixed "ssh" binary; argv built from a validated RepoURI (same pattern git/go-git use)
		cmd.Stderr = stderr
		// With stderr read here, a ControlMaster that ssh leaves in the
		// background would otherwise keep Output waiting for its end.
		cmd.WaitDelay = 2 * time.Second
		out, err := cmd.Output()
		if err != nil {
			return out, fmt.Errorf("ssh shell pipeline: %w", err)
		}
		return out, nil
	}
}

// ServerInfo returns hardcoded caps for the shell variant. There is no
// remote handshake — the "capabilities" are what the protocol can
// inherently do from POSIX + GNU find + coreutils. Concurrency 1
// because each call is one serial ssh invocation; the invoker's hash
// pool gets its parallelism from running multiple shellClient calls
// concurrently, not from the remote side.
func (c *shellClient) ServerInfo(_ context.Context) (*ServerCaps, error) {
	return &ServerCaps{
		WireVersion: WireVersion,
		DcfhVersion: RemoteDcfhVersion,
		HashAlgos:   []string{"sha1", "sha256", "sha512"},
		Concurrency: 1,
	}, nil
}

// Close is a no-op: each RPC owns its own ssh subprocess, there is no
// session-wide resource to release.
func (c *shellClient) Close() error { return nil }

// ScanMetadata runs the command of buildFindPipeline on the remote and parses
// the output. The scan fails if find does: it then missed something that it
// did not name in its output, only on stderr. It refuses a request
// that names paths: find could take one for an expression, such as -delete,
// and leaving them out silently would give a wrong answer. Ignore patterns
// are applied client-side after parsing — shell can't meaningfully
// compile regex ignores remotely, but the invoker already has the
// IgnoreManager, so we just filter here.
func (c *shellClient) ScanMetadata(ctx context.Context, req ScanRequest) (*ScanResponse, error) {
	if len(req.Paths) > 0 {
		return nil, fmt.Errorf("shell mode scans the whole tree only, not %q", req.Paths)
	}
	pipeline := buildFindPipeline(c.uri.Path)
	raw, err := c.runner(ctx, pipeline, os.Stderr) // host-key prompts, and messages of find
	if err != nil {
		return nil, err
	}
	files, unread, err := parseFindOutput(raw)
	if err != nil {
		return nil, fmt.Errorf("parse find output: %w", err)
	}
	// Before the filter: an ignore pattern can match ".".
	if slices.Contains(unread, ".") {
		return nil, rootError(c.uri.Path, syscall.EACCES)
	}
	ignorers, err := compileIgnorePatterns(req.Ignores)
	if err != nil {
		return nil, fmt.Errorf("compile ignores: %w", err)
	}
	files = slices.DeleteFunc(files, func(m FileMeta) bool { return pathIgnored(m.Path, ignorers) })
	unread = slices.DeleteFunc(unread, func(place string) bool { return pathIgnored(place, ignorers) })
	return &ScanResponse{Files: files, Unread: unread}, nil
}

// maxStderr is how much of the end of stderr goes into an error.
const maxStderr = 1024

// HashFiles runs the command of buildHashPipeline on the remote and parses the
// output. Paths that fail (missing / unreadable) produce no output line; we
// surface them as PathDigest{Err} to preserve the 1:1 order the caller
// expects. The tool then fails too, so its exit code does not tell a lost
// connection or root from an unreadable file: the line for /dev/null does.
// CacheMode is ignored — the shell variant is inherently stateless on the
// remote side.
func (c *shellClient) HashFiles(ctx context.Context, req HashRequest) (*HashResponse, error) {
	if len(req.Paths) == 0 {
		return &HashResponse{}, nil
	}
	tool, err := hashToolForAlgo(req.Algo)
	if err != nil {
		return nil, err
	}
	pipeline := buildHashPipeline(c.uri.Path, tool, req.Paths)
	raw, runErr := c.runner(ctx, pipeline, nil)
	digests, whole, err := parseHashOutput(raw, req.Paths)
	switch {
	case !whole && runErr != nil:
		// Before err: a tool that is killed can leave half a line.
		return nil, withStderr(runErr)
	case !whole:
		return nil, errors.New("the hash tool did not run to its end")
	case err != nil:
		return nil, fmt.Errorf("parse hash output: %w", err)
	}
	return &HashResponse{Digests: digests}, nil
}

// withStderr adds the end of what a failed command wrote to stderr.
func withStderr(err error) error {
	if ee, ok := errors.AsType[*exec.ExitError](err); ok {
		if text := bytes.TrimSpace(ee.Stderr); len(text) > 0 {
			return fmt.Errorf("%w: %s", err, SanitiseLabel(string(text[max(0, len(text)-maxStderr):])))
		}
	}
	return err
}

// buildFindPipeline assembles the remote shell command for ScanMetadata.
// find prints a record for every path, and a second one for a directory that
// it may not list or enter, which it then leaves alone. That way such a
// directory is no error, and the exit code tells whether there was any other.
// A file that disappears during the scan is none either.
//
// "-not" and not "!", which csh expands even in quotes. The parentheses are
// quoted for every shell.
//
// %p is the full path find sees; we start at "." and strip the "./" prefix
// in the parser.
func buildFindPipeline(root string) string {
	return fmt.Sprintf(
		"cd %s && find . -ignore_readdir_race -printf '%s' -type d '(' -not -readable -o -not -executable ')' -printf '%s' -prune",
		shellQuote(root),
		findPrintfFormat,
		findUnreadFormat,
	)
}

// findPrintfFormat is the GNU find -printf template. Ten fields, each ended by
// a NUL byte, which neither a name nor a link target can hold:
//
//	%p  path (relative to cd root)
//	%y  type letter (f|d|l|...)
//	%s  size in bytes
//	%m  octal permission bits
//	%U  numeric uid
//	%G  numeric gid
//	%T@ mtime seconds.nanoseconds
//	%C@ ctime seconds.nanoseconds
//	%D  device number
//	%l  link target (empty for non-symlinks)
//
// findUnreadFormat is the record of a directory that find could not look into,
// with a word for the type that %y never gives.
const (
	findFieldCount   = 10
	findPrintfFormat = `%p\0%y\0%s\0%m\0%U\0%G\0%T@\0%C@\0%D\0%l\0`
	findUnreadType   = "unread"
	findUnreadFormat = `%p\0` + findUnreadType + `\0\0\0\0\0\0\0\0\0`
)

// buildHashPipeline assembles the remote shell command for HashFiles.
// sha*sum is called with the relative paths after a chdir to root so
// its output lines carry the same relative paths the invoker passed,
// avoiding a server-side strip-prefix step. The last file is hashEndMarker, so
// its line shows that the tool ran to its end.
func buildHashPipeline(root, tool string, paths []string) string {
	quoted := make([]string, len(paths))
	for i, p := range paths {
		quoted[i] = shellQuote(p)
	}
	return fmt.Sprintf("cd %s && %s -- %s %s",
		shellQuote(root), tool, strings.Join(quoted, " "), hashEndMarker)
}

// hashEndMarker is a file that every remote side can read, and that no path in a
// repository can name.
const hashEndMarker = "/dev/null"

// hashToolForAlgo maps a dcfh algorithm name to the matching coreutils
// binary. Only sha1/sha256/sha512 are supported — matching ServerCaps.
func hashToolForAlgo(algo string) (string, error) {
	switch strings.ToLower(algo) {
	case "sha1":
		return "sha1sum", nil
	case "sha256":
		return "sha256sum", nil
	case "sha512":
		return "sha512sum", nil
	default:
		return "", fmt.Errorf("shell mode: unsupported hash algo %q", algo)
	}
}

// shellQuote returns s wrapped in single quotes, with the characters that are
// special even there moved outside and escaped, so the remote login shell
// reads one word: quotes in every shell, backslashes in fish, '!' in csh.
func shellQuote(s string) string {
	return "'" + shellQuoter.Replace(s) + "'"
}

var shellQuoter = strings.NewReplacer(`'`, `'\''`, `\`, `'\\'`, `!`, `'\!'`)

// parseFindOutput decodes the records of findPrintfFormat into a FileMeta
// slice sorted by path, and those of findUnreadFormat into the list of what
// find could not look at, which is never nil and can hold ".". Unknown file types
// (block/char/socket/pipe) are silently skipped — matches the local
// walker's coverage.
func parseFindOutput(raw []byte) (files []FileMeta, unread []string, err error) {
	// find always prints at least the record of ".".
	body, ok := strings.CutSuffix(string(raw), "\x00")
	fields := strings.Split(body, "\x00")
	if !ok || len(fields)%findFieldCount != 0 {
		return nil, nil, fmt.Errorf("want records of %d fields, got %d fields in %d bytes", findFieldCount, len(fields), len(raw))
	}
	files, unread = make([]FileMeta, 0, len(fields)/findFieldCount), []string{}
	for record := range slices.Chunk(fields, findFieldCount) {
		path := strings.TrimPrefix(record[0], "./")
		isUnread := record[1] == findUnreadType
		switch {
		case record[0] == "." && !isUnread:
		case strings.Contains(path, "\n"):
			// It would go into the command for hashing, and csh ends a quoted
			// word there.
			return nil, nil, fmt.Errorf("the name %q holds a newline, which shell mode does not support", path)
		case isUnread:
			unread = append(unread, path)
		default:
			meta, ok, err := parseFindRecord(path, record)
			if err != nil {
				return nil, nil, fmt.Errorf("%q: %w", path, err)
			}
			if ok {
				files = append(files, meta)
			}
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, unread, nil
}

// parseFindRecord decodes the record of the file at path. Returns ok=false
// for unsupported file types, which are dropped silently; a non-nil error
// indicates the record shape is unexpected and the whole response should be
// rejected.
func parseFindRecord(path string, fields []string) (FileMeta, bool, error) {
	kind, ok := findKindFromLetter(fields[1])
	if !ok {
		return FileMeta{}, false, nil
	}

	size, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil {
		return FileMeta{}, false, fmt.Errorf("find size %q: %w", fields[2], err)
	}
	perm, err := strconv.ParseUint(fields[3], 8, 32)
	if err != nil {
		return FileMeta{}, false, fmt.Errorf("find perm %q: %w", fields[3], err)
	}
	uid, err := strconv.ParseUint(fields[4], 10, 32)
	if err != nil {
		return FileMeta{}, false, fmt.Errorf("find uid %q: %w", fields[4], err)
	}
	gid, err := strconv.ParseUint(fields[5], 10, 32)
	if err != nil {
		return FileMeta{}, false, fmt.Errorf("find gid %q: %w", fields[5], err)
	}
	mtimeNs, err := parseFindEpochNs(fields[6])
	if err != nil {
		return FileMeta{}, false, fmt.Errorf("find mtime %q: %w", fields[6], err)
	}
	ctimeNs, err := parseFindEpochNs(fields[7])
	if err != nil {
		return FileMeta{}, false, fmt.Errorf("find ctime %q: %w", fields[7], err)
	}
	dev, err := strconv.ParseUint(fields[8], 10, 64)
	if err != nil {
		return FileMeta{}, false, fmt.Errorf("find dev %q: %w", fields[8], err)
	}

	meta := FileMeta{
		Path:    path,
		Kind:    kind,
		Size:    size,
		Mode:    uint32(perm) | typeModeBits(kind),
		UID:     uint32(uid),
		GID:     uint32(gid),
		MtimeNs: mtimeNs,
		CtimeNs: ctimeNs,
		Dev:     dev,
	}
	if kind == FileKindSymlink {
		meta.LinkTarget = fields[9]
	}
	return meta, true, nil
}

// findKindFromLetter maps %y output to FileKind. Block/char/socket/pipe
// collapse to ok=false so they're dropped — the dcfh index doesn't
// model them, matching makeFileMeta's default-case skip.
func findKindFromLetter(y string) (FileKind, bool) {
	switch y {
	case "f":
		return FileKindRegular, true
	case "d":
		return FileKindDir, true
	case "l":
		return FileKindSymlink, true
	default:
		return "", false
	}
}

// typeModeBits returns the os.FileMode type bits matching a FileKind so
// the synthesised Mode mirrors makeFileMeta's `Perm | ModeType` layout.
func typeModeBits(k FileKind) uint32 {
	switch k {
	case FileKindDir:
		return uint32(os.ModeDir)
	case FileKindSymlink:
		return uint32(os.ModeSymlink)
	default:
		return 0
	}
}

// parseFindEpochNs decodes a `%T@` or `%C@` value — "seconds.nanoseconds"
// with variable fractional precision — into int64 Unix nanoseconds. GNU
// find emits up to 9 fractional digits on ext4/xfs; older filesystems
// may give fewer. Pads or truncates to nine so the nanosecond field is
// always correctly scaled.
func parseFindEpochNs(s string) (int64, error) {
	secPart, frac, hasFrac := strings.Cut(s, ".")
	sec, err := strconv.ParseInt(secPart, 10, 64)
	if err != nil {
		return 0, err
	}
	if !hasFrac {
		return sec * 1_000_000_000, nil
	}
	switch {
	case len(frac) > 9:
		frac = frac[:9]
	case len(frac) < 9:
		frac += strings.Repeat("0", 9-len(frac))
	}
	ns, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, err
	}
	if sec < 0 {
		return sec*1_000_000_000 - ns, nil
	}
	return sec*1_000_000_000 + ns, nil
}

var hashNameUnescaper = strings.NewReplacer(`\\`, `\`, `\r`, "\r")

// parseHashOutput decodes `sha*sum` output into PathDigest entries in
// request order. Requested paths with no line get Err: they failed remotely.
// whole tells whether the tool got to hashEndMarker. A line that the tool cannot
// have written for this request is an error, and the first one is returned. The
// lines after it are read too, as whole depends on them.
func parseHashOutput(raw []byte, requested []string) (digests []PathDigest, whole bool, err error) {
	hashes := make(map[string]string, len(requested))
	for _, p := range requested {
		hashes[p] = ""
	}
	if len(raw) > 0 {
		for line := range bytes.SplitSeq(bytes.TrimSuffix(raw, []byte{'\n'}), []byte{'\n'}) {
			hash, name, ok := parseHashLine(line)
			_, asked := hashes[name]
			switch {
			case ok && name == hashEndMarker:
				whole = true
			case ok && asked:
				hashes[name] = hash
			case err == nil:
				err = fmt.Errorf("unexpected line %q", line[:min(len(line), 100)])
			}
		}
	}
	digests = make([]PathDigest, len(requested))
	for i, p := range requested {
		digests[i] = PathDigest{Path: p, Hash: hashes[p]}
		if hashes[p] == "" {
			digests[i].Err = "shell hash: no output line (missing or unreadable)"
		}
	}
	return digests, whole, err
}

// parseHashLine splits "<hash>  <name>", where a "*" for binary mode can stand
// in place of the second space.
//
// A line that starts with a backslash has an escaped name. Undone are the
// escapes of a backslash and of a carriage return, which some versions of
// coreutils escape and others do not; a name with a newline never gets here.
func parseHashLine(line []byte) (hash, name string, ok bool) {
	line, escaped := bytes.CutPrefix(line, []byte{'\\'})
	hashBytes, rest, _ := bytes.Cut(line, []byte{' '})
	if len(hashBytes) == 0 || len(rest) < 2 || rest[0] != ' ' && rest[0] != '*' {
		return "", "", false
	}
	name = string(rest[1:])
	if escaped {
		name = hashNameUnescaper.Replace(name)
	}
	return string(hashBytes), name, true
}
