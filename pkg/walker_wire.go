package dircachefilehash

import (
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
// which unread places matter.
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

	for _, meta := range resp.Files {
		select {
		case resultChan <- metaToScannedPath(meta, w.sess.uri.Path):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func (w *wireWalker) Close() error { return nil }

// checkScanReply refuses a reply that main.idx could not hold: every name must
// be a clean path below the root that fits into an entry, and come after the
// one before.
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
	case BESizeFromPathLen(len(name)) > format.MaxEntrySize:
		return badReplyName(name, "too long for an index entry")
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

// addReplyUnread checks the unread places of a reply, whose files
// checkScanReply has passed, and adds those that matter to an update of paths.
// A directory that is listed too was itself seen; anything else that is listed
// cannot be unread.
func addReplyUnread(unread *unreadPlaces, resp *ScanResponse, paths []string) error {
	for _, place := range resp.Unread {
		if err := checkReplyName(place); err != nil {
			return err
		}
		i, listed := slices.BinarySearchFunc(resp.Files, place, func(f FileMeta, name string) int {
			return strings.Compare(f.Path, name)
		})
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
		return nil, 0, fmt.Errorf("wire hasher: expected 1 digest for %s, got %d", relPath, len(resp.Digests))
	}
	d := resp.Digests[0]
	if d.Err != "" {
		return nil, 0, fmt.Errorf("wire hash %s: %s", relPath, d.Err)
	}
	b, err := hex.DecodeString(d.Hash)
	if err != nil {
		return nil, 0, fmt.Errorf("decode wire hash for %s: %w", relPath, err)
	}
	return b, algo.TypeID, nil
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
