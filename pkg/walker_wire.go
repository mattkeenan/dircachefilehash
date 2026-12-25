package dircachefilehash

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/mattkeenan/dircachefilehash/pkg/format"
)

// wireSession owns a lazily-dialled WireDriver for audit-mode repos.
// Shared between wireWalker and wireHasher so a single ssh subprocess
// serves both Diff's ScanMetadata and Apply's HashFiles traffic. Dial
// happens on first Walk/HashOne; until then Info/Config/Snapshots touch
// nothing off the invoker. Transport selection is owned by the factory:
// the wire variant dials ssh lazily, the shell variant hands in a pre-
// built shellClient so every Client() call returns immediately.
type wireSession struct {
	uri RepoURI

	mu     sync.Mutex
	client WireDriver
	closed bool
}

// Client returns the underlying WireDriver, dialling on first use when
// no pre-built client was supplied. The mutex is released around the
// dial so a concurrent Close can tear the session down without blocking
// on ssh startup latency; if two callers race the first dial, the
// loser's client is discarded. ctx only guards the start: the process
// belongs to the session and outlives the operation that dialled.
func (s *wireSession) Client(ctx context.Context) (WireDriver, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil, fmt.Errorf("wire session closed")
	}
	if s.client != nil {
		c := s.client
		s.mu.Unlock()
		return c, nil
	}
	s.mu.Unlock()

	// The remote login shell parses the command, so the path needs quoting.
	t, err := dialSSH(s.uri, []string{"dcfh", "remote", shellQuote(s.uri.Path)})
	if err != nil {
		return nil, err
	}
	fresh := NewWireClient(t)

	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.closed:
		_ = fresh.Close()
		return nil, fmt.Errorf("wire session closed")
	case s.client != nil:
		_ = fresh.Close()
		return s.client, nil
	default:
		s.client = fresh
		return fresh, nil
	}
}

func (s *wireSession) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if s.client == nil {
		return nil
	}
	return s.client.Close()
}

// wireWalker issues one ScanMetadata request per Walk and adapts the
// sorted []FileMeta response into the existing scannedPath channel so
// the downstream Hwang-Lin pipeline is unaware of the wire layer.
//
// The session is per-Repo (held by wireRepo); per-call params (symlinks mode,
// ignore lines) come from sr at Walk time. RawLines is reachable via
// sr.Store.ignoreManager.
type wireWalker struct {
	sess *wireSession
}

// Walk asks for the whole tree whatever the paths, and the comparison takes
// from it what lies inside them: dcfh remote fails on a path that does not
// exist, which an update of a removed directory needs. The paths only choose
// which unread places matter, and sr.named is looked up in the reply.
// Directories are not sent on, as a local walk does not name them either.
func (w *wireWalker) Walk(ctx context.Context, paths []string, sr *ScanRun, resultChan chan<- *scannedPath) error {
	defer close(resultChan)

	client, err := w.sess.Client(ctx)
	if err != nil {
		return err
	}

	ignores := sr.Store.ignoreManager.RawLines()
	resp, err := client.ScanMetadata(ctx, ScanRequest{
		Symlinks:   sr.SymlinkMode,
		Ignores:    ignores,
		WantUnread: true,
	})
	if err != nil {
		return err
	}
	if resp.Unread == nil {
		if sr.needUnreadList {
			return errors.New("the remote dcfh does not say what it could not read; upgrade it to update this repository")
		}
		sr.noUnreadList = true
	}
	if err := checkScanReply(resp.Files); err != nil {
		return err
	}
	// All of them before the first file is sent, so the comparison never
	// judges an entry too early.
	if err := addReplyUnread(&sr.unread, resp, paths); err != nil {
		return err
	}
	inReply := func(name string) bool {
		_, listed := findListed(resp.Files, name)
		// Shell mode can list a file without the directory it is in.
		below, _ := findListed(resp.Files, name+"/")
		return listed || below < len(resp.Files) && hasPathPrefix(resp.Files[below].Path, name) || sr.unread.covers(name)
	}
	if err := sr.Store.checkNamed(ctx, sr.named, inReply, "the scan of the remote side did not find it"); err != nil {
		return err
	}
	files := takeTooLong(&sr.unread, resp.Files, paths)

	sr.linkTargets = make(map[string]string)
	for _, meta := range files {
		if meta.Kind == FileKindSymlink && targetIsExact(meta) {
			sr.linkTargets[meta.Path] = meta.LinkTarget
		}
	}

	for _, meta := range files {
		if meta.Kind == FileKindDir {
			continue
		}
		select {
		case resultChan <- metaToScannedPath(meta, w.sess.uri.Path):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func (w *wireWalker) Close() error { return nil }

// targetIsExact reports whether the target of a symlink came over unchanged.
// JSON puts the three bytes of U+FFFD for each one that is not UTF-8, so a
// changed target is longer than the size says. Not ContainsRune: it also finds
// such single bytes, which shell mode reports as they are.
func targetIsExact(link FileMeta) bool {
	return link.LinkTarget != "" &&
		(!strings.Contains(link.LinkTarget, "\uFFFD") || int64(len(link.LinkTarget)) == link.Size)
}

// checkScanReply refuses a reply that main.idx could not hold: every name must
// be a clean path below the root, and come after the one before. Names that are
// too long are for takeTooLong.
func checkScanReply(files []FileMeta) error {
	prev := ""
	for _, f := range files {
		if err := checkReplyName(f.Path); err != nil {
			return err
		}
		if f.Path <= prev {
			return badReplyName(f.Path, "repeated or out of order")
		}
		prev = f.Path
	}
	return nil
}

// checkReplyName refuses a name that no path in the index can have.
func checkReplyName(name string) error {
	switch {
	case !filepath.IsLocal(name) || filepath.Clean(name) != name || name == ".":
		return badReplyName(name, "not a clean path below the root")
	case strings.ContainsRune(name, 0):
		return badReplyName(name, "holds a NUL byte")
	}
	return nil
}

func badReplyName(name, wrong string) error {
	hint := ""
	if strings.ContainsRune(name, '\uFFFD') {
		hint = " (the remote tree may hold names that are not valid UTF-8; ssh+shell:// can read them)"
	}
	return fmt.Errorf("bad scan reply from the remote side: entry %q: %s%s", name, wrong, hint)
}

// findListed looks name up in files that checkScanReply has passed. If it is
// not there, the index is that of the first one after it.
func findListed(files []FileMeta, name string) (int, bool) {
	return slices.BinarySearchFunc(files, name, func(f FileMeta, name string) int {
		return strings.Compare(f.Path, name)
	})
}

// addReplyUnread checks the unread places of a reply, whose files
// checkScanReply has passed, and adds those that matter to an update of paths.
// A directory that is listed too was itself seen; anything else that is listed
// cannot be unread.
func addReplyUnread(unread *unreadPlaces, resp *ScanResponse, paths []string) error {
	for _, place := range resp.Unread {
		if err := checkReplyName(place); err != nil {
			return err
		}
		i, listed := findListed(resp.Files, place)
		if listed && resp.Files[i].Kind != FileKindDir {
			return badReplyName(place, "listed as a file, and as unread")
		}
		leadsTo := func(p string) bool { return hasPathPrefix(p, place) }
		if !insidePaths(paths, place) && !slices.ContainsFunc(paths, leadsTo) {
			continue
		}
		if err := unread.add(place, listed); err != nil {
			return err
		}
	}
	return nil
}

// takeTooLong returns files without those whose path no entry can hold. Inside
// paths, each that is not a directory becomes an unread place, as a file that a
// local scan cannot open does; WireClient.ScanMetadata has refused those that may
// have another name. It reuses the memory of files.
func takeTooLong(unread *unreadPlaces, files []FileMeta, paths []string) []FileMeta {
	return slices.DeleteFunc(files, func(f FileMeta) bool {
		if len(f.Path) <= format.MaxPathLen {
			return false
		}
		if f.Kind != FileKindDir && insidePaths(paths, f.Path) {
			_ = unread.add(f.Path, placeNotSeen) // fails for the root only
		}
		return true
	})
}

// wireHasher hashes one file per call via a HashFiles wire round trip.
// TODO: batch HashFiles requests — every hash-pool worker currently
// serialises through WireClient.mu for one path at a time.
type wireHasher struct {
	sess *wireSession
	ms   *MetaStore

	algoOnce sync.Once
	algo     *HashAlgorithm
	algoErr  error
}

// resolveAlgo memoises the hash-algorithm lookup. Per-HashOne calls used
// to re-parse config for every file; the algorithm is fixed for the
// lifetime of a session, so once is enough.
func (h *wireHasher) resolveAlgo() (*HashAlgorithm, error) {
	h.algoOnce.Do(func() {
		h.algo, h.algoErr = h.ms.getDefaultHashAlgorithm()
	})
	return h.algo, h.algoErr
}

func (h *wireHasher) HashOne(ctx context.Context, relPath string, _ []byte) ([]byte, uint16, error) {
	client, err := h.sess.Client(ctx)
	if err != nil {
		return nil, 0, err
	}
	algo, err := h.resolveAlgo()
	if err != nil {
		return nil, 0, err
	}
	resp, err := client.HashFiles(ctx, HashRequest{Paths: []string{relPath}, Algo: algo.Name})
	if err != nil {
		return nil, 0, err
	}
	if len(resp.Digests) != 1 {
		return nil, 0, fmt.Errorf("the remote side sent %d hashes for one file", len(resp.Digests))
	}
	d := resp.Digests[0]
	if d.Path != relPath {
		return nil, 0, fmt.Errorf("the remote side sent the hash of another file, %q", d.Path)
	}
	if d.Err != "" {
		// The text is for the debug log, which does not escape it.
		return nil, 0, fmt.Errorf("%w: %s", errUnhashed, SanitiseLabel(d.Err))
	}
	b, err := decodeHash(d.Hash)
	if err != nil {
		return nil, 0, err
	}
	return b, algo.TypeID, nil
}

// decodeHash refuses what no hash can be. SetHash checks the length.
func decodeHash(s string) ([]byte, error) {
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("bad hash from the remote side: %w", err)
	}
	if len(bytes.Trim(b, "\x00")) == 0 {
		return nil, errors.New("bad hash from the remote side: empty, or all zeros")
	}
	return b, nil
}

// HashLink uses what the scan reported: the path means nothing on this machine.
func (h *wireHasher) HashLink(sr *ScanRun, relPath string) ([]byte, uint16, error) {
	algo, err := h.resolveAlgo()
	if err != nil {
		return nil, 0, err
	}
	target, ok := sr.linkTargets[relPath]
	if !ok {
		return nil, 0, fmt.Errorf("%w: the remote side did not report the exact target", errUnhashed)
	}
	return hashLinkTarget(algo, target), algo.TypeID, nil
}

func (h *wireHasher) Close() error { return nil }

// metaToScannedPath converts one wire FileMeta into the internal
// scannedPath used downstream by BEScanEntry and the Hwang-Lin
// callbacks. Ino is not on the wire and defaults to 0 — dcfh's
// comparison keys are (path, size, mtime, ctime), so this is sufficient.
func metaToScannedPath(m FileMeta, rootPath string) *scannedPath {
	info := &mockFileInfo{
		name:    filepath.Base(m.Path),
		size:    m.Size,
		mode:    os.FileMode(m.Mode),
		modTime: time.Unix(0, m.MtimeNs),
	}
	stat := &syscall.Stat_t{
		Dev:  m.Dev,
		Uid:  m.UID,
		Gid:  m.GID,
		Size: m.Size,
		Mode: m.Mode,
		Mtim: syscall.NsecToTimespec(m.MtimeNs),
		Ctim: syscall.NsecToTimespec(m.CtimeNs),
	}
	return &scannedPath{
		AbsPath:  filepath.Join(rootPath, m.Path),
		RelPath:  m.Path,
		Info:     info,
		StatInfo: stat,
	}
}
