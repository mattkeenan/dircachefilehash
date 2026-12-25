package dircachefilehash

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ErrRemoteNotImplemented is returned when a URI scheme requires a
// remote transport that is not yet available (Phase 2/3).
var ErrRemoteNotImplemented = errors.New("remote dcfh repositories are not yet supported (Phase 2)")

// Options carries command-level settings across the Repo boundary.
// It replaces the stringly-typed map[string]string flags dict at the
// invoker↔repo seam; wire-serialisable for remote transports.
type Options struct {
	Verbose          int    `json:"verbose,omitempty"`
	Filehash         string `json:"filehash,omitempty"`
	Symlinks         string `json:"symlinks,omitempty"`
	HashWorkers      int    `json:"hash_workers,omitempty"`
	IndexLockTimeout int    `json:"index_lock_timeout,omitempty"`
}

// toFlags converts Options to the internal map[string]string used by
// ApplyConfigOverrides. Empty/zero fields are omitted so they fall back
// to config defaults.
func (o Options) toFlags() map[string]string {
	flags := make(map[string]string)
	if o.Verbose > 0 {
		flags["v"] = fmt.Sprintf("%d", o.Verbose)
	}
	if o.Filehash != "" {
		flags["filehash"] = o.Filehash
	}
	if o.Symlinks != "" {
		flags["symlinks"] = o.Symlinks
	}
	if o.HashWorkers > 0 {
		flags["hash_workers"] = fmt.Sprintf("%d", o.HashWorkers)
	}
	if o.IndexLockTimeout > 0 {
		flags["index_lock_timeout"] = fmt.Sprintf("%d", o.IndexLockTimeout)
	}
	return flags
}

// RepoInfo is the header-level information every CLI command prints.
type RepoInfo struct {
	RootDir        string    `json:"root_dir"`
	MetaDir        string    `json:"meta_dir"`
	EntryCount     int       `json:"entry_count"`
	IndexFile      string    `json:"index_file"`
	IndexTimestamp time.Time `json:"index_timestamp"`
}

// RepoStats reports aggregate counts and total size for the active index.
// Named distinctly from the existing MetaStore.Stats method to avoid
// collision in wrapper code.
type RepoStats struct {
	FileCount int   `json:"file_count"`
	TotalSize int64 `json:"total_size"`
}

// DiffRequest selects what Diff should compare against the filesystem;
// Diff always covers the entire repository. Diff is DiffRefs over the
// default (main, fs-scan) pair.
//
// Prints/Ignores carry --print/--ignore scope segments (see
// BuildPrintIgnoreTree); Ignores additionally short-circuit the scan
// walker via ms.scanIgnore so non-matching files are never hashed.
// NoIgnoreFile suppresses .dcfh/ignore for the run.
//
// Filter is the legacy single-segment alias used by callers that haven't
// migrated to the print/ignore vocabulary. When Prints is empty and
// Filter is non-zero, Filter is promoted into a single print segment so
// the predicate shape is identical to the old `Filter`-only path.
//
// Diff is a structured delta, not a listing — it reports which entries
// were added, modified, or deleted relative to the baseline index. The
// CLI surface is `dcfh status` (≡ `dcfh diff main..filesystem`).
type DiffRequest struct {
	Options      Options         `json:"options"`
	Prints       []FilterOptions `json:"prints,omitempty"`
	Ignores      []FilterOptions `json:"ignores,omitempty"`
	NoIgnoreFile bool            `json:"no_ignore_file,omitempty"`
	Filter       FilterOptions   `json:"filter,omitzero"`
}

// DiffRefsRequest drives the generalised Diff engine, comparing two index
// references identified by selector strings (see ResolveIndexSelectors for
// the vocabulary). Empty Left defaults to "main"; empty Right defaults to
// "fs-scan", giving the historical dcfh-status semantics by default.
//
// Prints/Ignores/NoIgnoreFile/Filter mirror DiffRequest — Ignores
// short-circuits the scan walker when right="fs-scan", and the output
// predicate is the BuildPrintIgnoreTree composition.
type DiffRefsRequest struct {
	Options      Options         `json:"options"`
	Left         string          `json:"left,omitempty"`
	Right        string          `json:"right,omitempty"`
	Prints       []FilterOptions `json:"prints,omitempty"`
	Ignores      []FilterOptions `json:"ignores,omitempty"`
	NoIgnoreFile bool            `json:"no_ignore_file,omitempty"`
	Filter       FilterOptions   `json:"filter,omitzero"`
}

// ApplyRequest is the analogue of DiffRequest for Apply (dcfh update).
//
// Ignores short-circuits the scan walker (push-down — non-matching files
// are not rescanned/rehashed) and NoIgnoreFile suppresses .dcfh/ignore
// for the run. Prints and Filter have no effect on Apply: there is no
// output predicate to apply (update writes the index, not a listing).
// They are accepted on the request shape for symmetry with Diff so a
// single CLI parser can populate either.
type ApplyRequest struct {
	Options Options `json:"options"`
	// Paths are absolute, or relative to the root of the repository. One that
	// names nothing, on disk or in main.idx, is an error.
	Paths        []string        `json:"paths,omitempty"`
	Prints       []FilterOptions `json:"prints,omitempty"`
	Ignores      []FilterOptions `json:"ignores,omitempty"`
	NoIgnoreFile bool            `json:"no_ignore_file,omitempty"`
	Filter       FilterOptions   `json:"filter,omitzero"`

	// DryRun does all but replace the index files. The result is that of the
	// real run, and has the changed paths as with CollectChanges. The hashes are
	// not kept.
	DryRun bool `json:"dry_run,omitempty"`

	// CollectChanges, when true, asks Apply to record the op-classified
	// changed paths on UpdateResult.Added/Modified/Deleted so the
	// post-run interactive-tree viewer can label them. Default-off keeps
	// the non-interactive path byte-for-byte unchanged (no collector is
	// attached, so the pipeline behaves exactly as before).
	CollectChanges bool `json:"collect_changes,omitempty"`
}

// GroupsRequest selects duplicate-detection options. Filter holds the
// dupes-specific bits (Paths, Exclusive, IgnoreHardlinks) plus a
// pre-built Predicate FilterExpr. When a remote transport lands it
// will need to ship the predicate inputs separately (FilterExpr is
// json:"-" on DupeFilter); add a wire shape then.
type GroupsRequest struct {
	Options Options    `json:"options"`
	Filter  DupeFilter `json:"filter,omitzero"`
}

// UpdateResult summarises what Apply did or, in a dry run, would have done.
// It stays valid after the repository is closed.
type UpdateResult struct {
	FileCount    int      `json:"file_count"`
	TotalSize    int64    `json:"total_size"`
	PathsUpdated []string `json:"paths_updated,omitempty"`

	// Added/Modified/Deleted are the op-classified changed paths from the
	// canonical update pass. Distinct from PathsUpdated (which echoes the
	// requested path args, not results). Populated only when
	// ApplyRequest.CollectChanges or DryRun is set; nil otherwise.
	Added    []string `json:"added,omitempty"`
	Modified []string `json:"modified,omitempty"`
	Deleted  []string `json:"deleted,omitempty"`

	// DeletedSizes maps each deleted path to its last-known size, so the
	// post-update viewer can rank deletions by bytes (the entry is gone
	// from the merged index after the rename). Populated alongside Deleted
	// when CollectChanges or DryRun is set; nil otherwise (omitempty ⇒ absent on the
	// status path, which sources deleted sizes from the in-index tombstone).
	DeletedSizes map[string]int64 `json:"deleted_sizes,omitempty"`

	// Warnings are non-fatal problems, such as a new main index that could
	// not be renamed into place and was retained. They carry local paths,
	// so they are not for the wire (Apply is local-only).
	Warnings []string `json:"warnings,omitempty"`
}

// TreeOption configures PostRunTree.
type TreeOption func(*treeConfig)

type treeConfig struct {
	ref IndexRef
}

// WithTreeRef sources the tree from ref instead of the merged index. Pass
// the IndexRef the diff already resolved, not a selector to re-parse:
// `scan`/`all` glob transient files and could resolve differently after
// the run. fs-scan maps to cache+main, which post-refresh is the scanned
// state, so the tree never walks the filesystem.
//
// Argv-provenance invariant: a RefTypeFile ref's Path comes from
// resolveOneSelector's unconfined fall-through, exactly as
// DiffRefsRequest.Left/Right does. Never build one from wire input.
func WithTreeRef(ref IndexRef) TreeOption {
	return func(c *treeConfig) { c.ref = ref }
}

// Repo is the transport-neutral surface that every CLI command uses.
// Implementations: localRepo wrapping a MetaStore; the MetaStore's
// walker/hasher pair is swapped to the wire-backed pair for ssh:// roots.
// colocatedRepo (Phase 3) will proxy the full interface.
//
// Session semantics: Repo owns index handles / RPC sessions. Close releases
// them. Snapshots() and Config() return views into the same session —
// they do not need independent Close calls.
type Repo interface {
	Close() error

	Info(ctx context.Context) (*RepoInfo, error)
	Stats(ctx context.Context) (*RepoStats, error)

	Diff(ctx context.Context, req DiffRequest) (*StatusResult, error)
	DiffRefs(ctx context.Context, req DiffRefsRequest) (*StatusResult, error)
	Apply(ctx context.Context, req ApplyRequest) (*UpdateResult, error)
	Groups(ctx context.Context, req GroupsRequest) ([]DuplicateGroup, error)
	Filter(ctx context.Context, req FilterRequest) (*FilterResult, error)

	// Fix repairs a single-source index, mirroring Filter: it resolves the
	// IndexSelectors, confines every write destination to the repo's MetaDir
	// (D2/NFR4), and runs the FixRequest's command batch. For a wireRepo this
	// acts on the invoker-side MetaDir (remote-fix semantics are out of scope).
	Fix(ctx context.Context, req FixRequest) (*FixResult, error)

	// PostRunTree builds the read-only interactive-tree view, labelled by
	// cs, from an index read — never a filesystem walk. The source defaults
	// to the post-run merged index (cache+main); WithTreeRef selects another
	// ref, e.g. a diff's right side. Intended to be called by the local CLI
	// behind the TTY/non-JSON guard after Diff/Apply completes. For a
	// wireRepo this reads the local invoker-side state, so the viewer is
	// scoped to local-TTY use (the call-site guard enforces this).
	PostRunTree(ctx context.Context, cs ChangeSet, opts ...TreeOption) (*Tree, error)

	Snapshots() SnapshotRepo
	Config() ConfigRepo
}

// SnapshotRepo exposes snapshot primitives on an open Repo.
type SnapshotRepo interface {
	Create(ctx context.Context, tags []string) (*SnapshotMetadata, error)
	List(ctx context.Context) ([]*SnapshotMetadata, error)
	Prune(ctx context.Context, policy RetentionPolicy, dryRun bool) ([]string, error)
	Delete(ctx context.Context, id string) error
}

// ConfigRepo exposes configuration primitives on an open Repo.
type ConfigRepo interface {
	Get(ctx context.Context) (*AllConfig, error)
	Set(ctx context.Context, key, value string) error
}

// RepoURI is the parsed form of a repository specifier. For Phase 1 only
// file:// (implicit or explicit) is supported; ssh:// parses but returns
// ErrRemoteNotImplemented from the factories.
type RepoURI struct {
	Scheme    string // "file" or "ssh"
	Transport string // ssh only: "wire" (default) or "shell"
	User      string // ssh only
	Host      string // ssh only
	Port      string // ssh only
	Path      string // filesystem path (absolute for file, server path for ssh)
}

// Transport constants for RepoURI.Transport (ssh scheme only).
const (
	TransportWire  = "wire"  // framed JSON-RPC to `dcfh remote` (default)
	TransportShell = "shell" // shell pipeline (find -printf + sha256sum)
)

// sshNameRE is what a host or user in an ssh URI may look like. ssh reads a
// leading '-' as an option, and the user's own ssh config can put either name
// into a shell command (ProxyCommand, Match exec); both can run commands.
var sshNameRE = regexp.MustCompile(`^[\pL\pN_:][-\pL\pN._+:%]*$`)

const sshNameRule = "must start with a letter, digit, '_' or ':', and contain only those and - . + %"

// String renders a RepoURI as its canonical string form — symmetric with
// ParseRepoURI, so round-trips preserve all components. Bare ssh:// is
// emitted for Transport=="wire" (the default) and ssh+shell:// for shell.
func (u RepoURI) String() string {
	switch u.Scheme {
	case "ssh":
		s := "ssh"
		if u.Transport == TransportShell {
			s += "+shell"
		}
		s += "://"
		if u.User != "" {
			s += u.User + "@"
		}
		s += u.Host
		if u.Port != "" {
			s += ":" + u.Port
		}
		s += u.Path
		return s
	case "file":
		return "file://" + u.Path
	default:
		return u.Path
	}
}

// IsRemote reports whether s references a remote repository (scheme
// other than "file"). The check is cheap and avoids parsing for the
// common dispatch decision.
func IsRemote(s string) bool {
	return strings.Contains(s, "://") && !strings.HasPrefix(s, "file://")
}

// ParseRepoURI parses a string into a RepoURI. Accepts:
//   - bare absolute path (/abs/foo.dcfh) → file scheme
//   - bare relative path (./rel) → file scheme, resolved to absolute
//   - file:///abs/path → file scheme
//   - ssh://[user@]host[:port]/path → ssh scheme, wire transport (default)
//   - ssh+wire://[user@]host[:port]/path → ssh scheme, wire transport (explicit)
//   - ssh+shell://[user@]host[:port]/path → ssh scheme, shell transport
//
// Phase 1 rejects ssh:// on --meta-dir via the factory, not here; parsing
// succeeds so error messages can reference the parsed components.
func ParseRepoURI(s string) (RepoURI, error) {
	if s == "" {
		return RepoURI{}, fmt.Errorf("empty repository URI")
	}

	if transport, rest, ok := cutSSHScheme(s); ok {
		slash := strings.Index(rest, "/")
		if slash < 0 {
			return RepoURI{}, fmt.Errorf("ssh URI missing path: %s", s)
		}
		authority := rest[:slash]
		path := rest[slash:]

		var user, hostport string
		if before, after, ok := strings.Cut(authority, "@"); ok {
			user = before
			hostport = after
		} else {
			hostport = authority
		}

		var host, port string
		if colon := strings.LastIndex(hostport, ":"); colon >= 0 {
			host = hostport[:colon]
			port = hostport[colon+1:]
		} else {
			host = hostport
		}
		if host == "" {
			return RepoURI{}, fmt.Errorf("ssh URI missing host: %s", s)
		}
		if !sshNameRE.MatchString(host) {
			return RepoURI{}, fmt.Errorf("ssh URI host %q %s", host, sshNameRule)
		}
		if user != "" && !sshNameRE.MatchString(user) {
			return RepoURI{}, fmt.Errorf("ssh URI user %q %s", user, sshNameRule)
		}
		if port != "" {
			if _, err := strconv.ParseUint(port, 10, 16); err != nil {
				return RepoURI{}, fmt.Errorf("ssh URI port: %w", err)
			}
		}
		return RepoURI{Scheme: "ssh", Transport: transport, User: user, Host: host, Port: port, Path: path}, nil
	}

	if after, ok := strings.CutPrefix(s, "file://"); ok {
		path := after
		if !filepath.IsAbs(path) {
			return RepoURI{}, fmt.Errorf("file:// URI requires an absolute path: %s", s)
		}
		return RepoURI{Scheme: "file", Path: path}, nil
	}

	if scheme, _, ok := strings.Cut(s, "://"); ok {
		return RepoURI{}, fmt.Errorf("unsupported URI scheme %q (supported: file, ssh, ssh+wire, ssh+shell)", scheme)
	}

	abs, err := filepath.Abs(s)
	if err != nil {
		return RepoURI{}, fmt.Errorf("failed to resolve path %q: %w", s, err)
	}
	return RepoURI{Scheme: "file", Path: abs}, nil
}

// cutSSHScheme strips a recognised ssh scheme prefix from s and returns
// the resolved transport plus the remainder. Bare ssh:// is shorthand
// for ssh+wire:// (the default). Unknown ssh+foo:// schemes return ok=false
// so the caller can surface them via the unsupported-scheme error path.
func cutSSHScheme(s string) (transport, rest string, ok bool) {
	if after, hit := strings.CutPrefix(s, "ssh+wire://"); hit {
		return TransportWire, after, true
	}
	if after, hit := strings.CutPrefix(s, "ssh+shell://"); hit {
		return TransportShell, after, true
	}
	if after, hit := strings.CutPrefix(s, "ssh://"); hit {
		return TransportWire, after, true
	}
	return "", "", false
}

// OpenRepo opens an existing repository. In Phase 1 only file:// is
// supported; ssh:// returns ErrRemoteNotImplemented.
//
// metaDirSpec is either a path or a URI identifying the metadata directory
// (the .dcfh or *.dcfh directory). The factory resolves rootDir via
// ResolveRepository / DiscoverRepository as appropriate.
func OpenRepo(ctx context.Context, metaDirSpec string) (Repo, error) {
	uri, err := ParseRepoURI(metaDirSpec)
	if err != nil {
		return nil, err
	}
	switch uri.Scheme {
	case "file":
		return openRepoFromMetaDir(ctx, uri.Path)
	case "ssh":
		return nil, fmt.Errorf("--meta-dir does not accept ssh:// (put the URI in [repository] root instead): %s", metaDirSpec)
	default:
		return nil, fmt.Errorf("unsupported scheme %q", uri.Scheme)
	}
}

// CreateRepo creates a new repository on disk and returns an open Repo
// handle for it. Used by `dcfh init`. metaDirSpec may be empty (meaning
// ".dcfh" under rootDir) or point to an external *.dcfh directory.
//
// rootDir may be an ssh:// URI to create an audit repository: the .dcfh
// lives locally (metaDirSpec is required in this case) and the remote
// URI is persisted in [repository] root. Subsequent Diff/Apply calls
// drive the audit protocol against that host.
func CreateRepo(ctx context.Context, rootDir, metaDirSpec string) (Repo, error) {
	if rootDir == "" {
		return nil, fmt.Errorf("CreateRepo requires a root directory")
	}

	if IsRemote(rootDir) {
		rootURI, err := ParseRepoURI(rootDir)
		if err != nil {
			return nil, fmt.Errorf("invalid remote root %q: %w", rootDir, err)
		}
		if rootURI.Scheme != "ssh" {
			return nil, fmt.Errorf("unsupported remote scheme %q (only ssh is supported)", rootURI.Scheme)
		}
		if metaDirSpec == "" {
			return nil, fmt.Errorf("audit repositories require --meta-dir (the local .dcfh directory)")
		}
		metaURI, err := ParseRepoURI(metaDirSpec)
		if err != nil {
			return nil, err
		}
		if metaURI.Scheme != "file" {
			return nil, fmt.Errorf("--meta-dir must be a local path for audit repositories")
		}
		return createWireRepo(ctx, metaURI.Path, rootURI)
	}

	if metaDirSpec == "" {
		return createLocalRepo(ctx, rootDir, "")
	}

	uri, err := ParseRepoURI(metaDirSpec)
	if err != nil {
		return nil, err
	}
	switch uri.Scheme {
	case "file":
		return createLocalRepo(ctx, rootDir, uri.Path)
	case "ssh":
		return nil, fmt.Errorf("--meta-dir does not accept ssh:// (put the URI in rootDir instead): %s", metaDirSpec)
	default:
		return nil, fmt.Errorf("unsupported scheme %q", uri.Scheme)
	}
}
