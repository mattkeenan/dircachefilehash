package dircachefilehash

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
)

// scanWritePolicy selects the inclusion rules for scanWriteSink. The two
// callers — `dcfh update` (main.idx) and the cache-refresh half of
// `dcfh status` / fs-scan (cache.idx) — share most pipeline plumbing and
// differ only in what to write per case:
//
//	scanWriteCanonical → write every on-disk entry, no deletions, and
//	                     outside the paths of the run the old entries.
//	                     Used for main.idx; the file IS the canonical
//	                     view of all known files with their hashes.
//
//	scanWriteDelta     → write only changes, keep deletions.
//	                     Used for cache.idx; the file IS the diff vs main.
type scanWritePolicy int

const (
	scanWriteCanonical scanWritePolicy = iota
	scanWriteDelta
)

// scanWriteSink is the unified pipeline-internal ComparisonSink. It
// classifies comparison results, decides hash-vs-bypass routing, and
// emits PipelineEntry values; the writer stage downstream decides which
// file to flush them to.
//
// hashLookup is an optional pre-loaded skiplist consulted to skip
// re-hashing when metadata indicates a change but a previous run already
// hashed the new bytes (cache.idx serves as that lookup). nil means that no
// hashes are known.
//
// record's path strings are not cloned: UpdateResult's Added/Modified/
// Deleted/DeletedSizes alias the main/cache mappings and must not outlive
// MetaStore.Close — unlike a DiffRefs result, whose paths are cloned as
// they are recorded.
type scanWriteSink struct {
	ctx        context.Context
	reorder    *reorderBuffer
	hashLookup *skiplistWrapper
	policy     scanWritePolicy
	hashCh     chan<- *PipelineEntry
	bypassCh   chan<- *PipelineEntry
	collector  *changeCollector

	// paths limits what the scan decides: outside them nothing was looked at,
	// so a file that the scan does not name is not a deleted one, and the old
	// entry stays. Empty means that everything was scanned.
	paths []string

	// unread is what the scan could not look at. A file there that the scan does
	// not name is not a deleted one either.
	unread *unreadPlaces
}

// newScanWriteSink creates the unified update/cache-refresh sink. The
// caller must close hashCh and bypassCh only after Close() returns.
//
// Every entry takes its place in reorder before it is sent, so the sink
// waits there while the buffer is full; ctx ends that wait and the sends.
//
// collector is the optional post-run change-set recorder, for update only.
// nil disables recording entirely.
func newScanWriteSink(ctx context.Context, reorder *reorderBuffer, hashLookup *skiplistWrapper, policy scanWritePolicy, hashCh, bypassCh chan<- *PipelineEntry, collector *changeCollector) *scanWriteSink {
	return &scanWriteSink{
		ctx:        ctx,
		reorder:    reorder,
		hashLookup: hashLookup,
		policy:     policy,
		hashCh:     hashCh,
		bypassCh:   bypassCh,
		collector:  collector,
	}
}

// record appends an op-classified path to the collector (if any). On a
// RelativePath() error the path is dropped — the viewer pane is
// cosmetic and must never abort an otherwise-successful update. For a
// deletion it also captures the entry's last-known size (the left entry,
// before the rename discards it); a FileSize() error drops to size 0,
// mirroring the path-error policy (task 12, KD3).
func (s *scanWriteSink) record(op PipelineOp, entry BinaryEntryInterface) {
	if s.collector == nil {
		return
	}
	path, err := entry.RelativePath()
	if err != nil {
		return
	}
	var size int64
	if op == OpDeleted {
		size, _ = entry.FileSize() // err → 0; pane is cosmetic
	}
	s.collector.add(op, path, size)
}

// insidePaths reports whether path is one of paths or lies below one. Without
// paths, everything is inside.
func insidePaths(paths []string, path string) bool {
	return len(paths) == 0 || slices.ContainsFunc(paths, func(p string) bool {
		return hasPathPrefix(path, p)
	})
}

// inside reports whether the scan decides about entry.
func (s *scanWriteSink) inside(entry BinaryEntryInterface) (bool, error) {
	if len(s.paths) == 0 {
		return true, nil
	}
	path, err := entry.RelativePath()
	if err != nil {
		return false, fmt.Errorf("failed to get entry path: %w", err)
	}
	return insidePaths(s.paths, path), nil
}

// OnMatch handles entries present in both the existing index and the scan.
// No shouldIndex check needed — the scanner already filters by symlink mode
// and ignore patterns before entries reach this sink.
func (s *scanWriteSink) OnMatch(left, right BinaryEntryInterface) error {
	// A left entry marked as deleted counts as not there.
	if isDeleted, err := left.IsDeleted(); err == nil && isDeleted {
		return s.OnRightOnly(right)
	}
	// Before needsHash, which is also true when a field cannot be read.
	inside, err := s.inside(left)
	if err != nil {
		return err
	}
	if !inside {
		return s.emit(&PipelineEntry{Entry: left})
	}

	if !needsHash(left, right) {
		if s.policy == scanWriteCanonical {
			return s.emit(&PipelineEntry{Entry: left})
		}
		return nil
	}
	s.record(OpModified, right)
	return s.emitHashed(right, left, OpModified)
}

// OnLeftOnly handles entries only in the existing index. Outside the paths, and
// where the scan could not look, they stay as they are. All others are deleted
// from disk: Canonical drops them (main.idx omits deletions); Delta keeps them
// so the cache reflects what was removed.
func (s *scanWriteSink) OnLeftOnly(entry BinaryEntryInterface) error {
	// An already-tombstoned left entry is not a new deletion — skip it
	// for both the change-set and the emit (matches diffComparisonSink).
	if isDeleted, err := entry.IsDeleted(); err == nil && isDeleted {
		return nil
	}
	path, err := entry.RelativePath()
	if err != nil {
		return fmt.Errorf("failed to get entry path: %w", err)
	}
	if !insidePaths(s.paths, path) {
		return s.emit(&PipelineEntry{Entry: entry})
	}
	// The scan could not look there: main.idx keeps the entry, and nothing in
	// cache.idx means "as in main.idx".
	if s.unread.covers(path) {
		if s.policy == scanWriteCanonical {
			return s.emit(&PipelineEntry{Entry: entry})
		}
		return nil
	}
	s.record(OpDeleted, entry)
	if s.policy == scanWriteCanonical {
		// Canonical (main.idx) omits deletions from the written index,
		// but the change-set still wants them — recorded above.
		return nil
	}
	return s.emit(&PipelineEntry{Entry: entry, Operation: OpDeleted})
}

// OnRightOnly handles entries only in the scan (new files). Both policies
// write them, except outside the paths.
func (s *scanWriteSink) OnRightOnly(entry BinaryEntryInterface) error {
	if inside, err := s.inside(entry); err != nil || !inside {
		return err
	}
	s.record(OpNewFile, entry)
	return s.emitHashed(entry, nil, OpNewFile)
}

// emitHashed routes a known-changed scan entry: try the optional hash
// lookup first (cache hit → bypass the hash workers), otherwise submit
// for hashing. Shared by OnMatch's modified branch and OnRightOnly. old is the
// entry of main.idx, or nil.
func (s *scanWriteSink) emitHashed(scanned, old BinaryEntryInterface, op PipelineOp) error {
	if s.hashLookup != nil {
		path, err := scanned.RelativePath()
		if err != nil {
			return fmt.Errorf("failed to get scanned path: %w", err)
		}
		if cached := s.hashLookup.FindAsInterface(path); cached != nil {
			// The file exists, so an entry marked as deleted is no source.
			deleted, err := cached.IsDeleted()
			if err == nil && !deleted && !needsHash(cached, scanned) {
				return s.emit(&PipelineEntry{Entry: cached, Operation: op})
			}
		}
	}
	pe := &PipelineEntry{Entry: scanned, Operation: op, NeedsHash: true}
	// Nothing in cache.idx means "as in main.idx" already. A directory, from an
	// older version, is not what the file was before.
	if s.policy == scanWriteCanonical && old != nil {
		if mode, err := old.Mode(); err == nil && !os.FileMode(mode).IsDir() {
			pe.Old = old
		}
	}
	return s.emit(pe)
}

// Close signals that no more entries will arrive. Closes both output channels.
func (s *scanWriteSink) Close() error {
	close(s.hashCh)
	close(s.bypassCh)
	return nil
}

// emit gives pe its place, waiting for one if need be, and sends it to the
// channel that NeedsHash names.
func (s *scanWriteSink) emit(pe *PipelineEntry) error {
	seq, err := s.reorder.Reserve(s.ctx)
	if err != nil {
		return err
	}
	pe.SeqNum = seq
	ch := s.bypassCh
	if pe.NeedsHash {
		ch = s.hashCh
	}
	select {
	case ch <- pe:
		return nil
	case <-s.ctx.Done():
		return s.ctx.Err()
	}
}

// diffComparisonSink implements ComparisonSink for the generic Diff engine.
// It accumulates a *StatusResult directly during the Hwang-Lin walk by
// classifying every comparison purely on hash equality — no metadata
// fast-path, no cache lookup, no hashing.
//
// Pre-condition: both iterators must already carry hashes for every live
// entry. The Diff engine guarantees this by routing fs-scan refs through
// a cache-refreshing materialiser before opening them.
//
// Deleted entries are treated as "not present on that side": a deleted left
// + live right collapses to OnRightOnly (added); the symmetric case
// collapses to OnLeftOnly (deleted); both-deleted is silently dropped.
//
// filter, when non-nil, gates whether an entry contributes to the result
// (path slice + byte counter). The right entry is evaluated for OnMatch
// — that's the post-change shape users filter on. Failed predicate
// evaluations are silently dropped (treated as non-match) to keep status
// useful in the face of e.g. a transient mmap error on one entry.
//
// unread, when non-nil, names what the fs-scan side could not look at. That
// side answers there with the entry of main.idx, so nothing below is compared.
type diffComparisonSink struct {
	result *StatusResult
	filter FilterExpr
	ctx    *FilterContext
	unread *unreadPlaces
}

func newDiffComparisonSink(filter FilterExpr) *diffComparisonSink {
	return &diffComparisonSink{
		result: &StatusResult{
			Modified: make([]string, 0),
			Added:    make([]string, 0),
			Deleted:  make([]string, 0),
		},
		filter: filter,
		ctx:    &FilterContext{IndexType: "diff"},
	}
}

// keep returns true when entry was looked at, and passes the filter (or no
// filter is set).
// Errors collapse to "skip this entry" — see the type comment for why.
func (s *diffComparisonSink) keep(entry BinaryEntryInterface) bool {
	if path, err := entry.RelativePath(); err == nil && s.unread.covers(path) {
		return false
	}
	if s.filter == nil {
		return true
	}
	ok, err := s.filter.Evaluate(entry, s.ctx)
	return err == nil && ok
}

func (s *diffComparisonSink) OnMatch(left, right BinaryEntryInterface) error {
	leftDel, _ := left.IsDeleted()
	rightDel, _ := right.IsDeleted()

	if leftDel && rightDel {
		return nil
	}
	if leftDel {
		// Already know rightDel==false; avoid re-checking inside the helper.
		if !s.keep(right) {
			return nil
		}
		return s.recordAdded(right)
	}
	if rightDel {
		if !s.keep(left) {
			return nil
		}
		return s.recordDeleted(left)
	}

	leftHash, err := left.Hash()
	if err != nil {
		return fmt.Errorf("diff: left hash: %w", err)
	}
	rightHash, err := right.Hash()
	if err != nil {
		return fmt.Errorf("diff: right hash: %w", err)
	}
	if leftHash == rightHash {
		return nil
	}

	if !s.keep(right) {
		return nil
	}
	path, err := right.RelativePath()
	if err != nil {
		return fmt.Errorf("diff: right path: %w", err)
	}
	size, _ := right.FileSize()
	s.result.Modified = append(s.result.Modified, strings.Clone(path))
	s.result.ModifiedBytes += size
	return nil
}

func (s *diffComparisonSink) OnLeftOnly(entry BinaryEntryInterface) error {
	if d, _ := entry.IsDeleted(); d {
		return nil
	}
	if !s.keep(entry) {
		return nil
	}
	return s.recordDeleted(entry)
}

func (s *diffComparisonSink) OnRightOnly(entry BinaryEntryInterface) error {
	if d, _ := entry.IsDeleted(); d {
		return nil
	}
	if !s.keep(entry) {
		return nil
	}
	return s.recordAdded(entry)
}

// recordAdded / recordDeleted append to the result without re-checking
// the deletion bit — callers (OnMatch, OnLeftOnly, OnRightOnly) have
// already settled it.
//
// Paths are cloned as they are recorded, while their page is still
// resident: the result may outlive MetaStore.Close, and cloning only at the
// end would refault every page holding a changed path after the iterators
// have dropped the mapping.
func (s *diffComparisonSink) recordAdded(entry BinaryEntryInterface) error {
	path, err := entry.RelativePath()
	if err != nil {
		return fmt.Errorf("diff: right path: %w", err)
	}
	size, _ := entry.FileSize()
	s.result.Added = append(s.result.Added, strings.Clone(path))
	s.result.AddedBytes += size
	return nil
}

func (s *diffComparisonSink) recordDeleted(entry BinaryEntryInterface) error {
	path, err := entry.RelativePath()
	if err != nil {
		return fmt.Errorf("diff: left path: %w", err)
	}
	path = strings.Clone(path)
	size, _ := entry.FileSize()
	s.result.Deleted = append(s.result.Deleted, path)
	s.result.DeletedBytes += size
	if s.result.DeletedSizes == nil {
		s.result.DeletedSizes = make(map[string]int64)
	}
	s.result.DeletedSizes[path] = size
	return nil
}

func (s *diffComparisonSink) Close() error { return nil }

// sinkCallbackAdapter wraps a ComparisonSink as a HwangLinCallback so it can
// be used with the existing hwangLin function without modifying it.
type sinkCallbackAdapter struct {
	CallbackBase
	sink ComparisonSink
}

// newSinkCallbackAdapter creates a HwangLinCallback that delegates to a ComparisonSink.
func newSinkCallbackAdapter(sink ComparisonSink) *sinkCallbackAdapter {
	return &sinkCallbackAdapter{
		CallbackBase: CallbackBase{name: "pipeline"},
		sink:         sink,
	}
}

func (a *sinkCallbackAdapter) OnComparison(
	result ComparisonResult,
	leftEntry, rightEntry BinaryEntryInterface,
	leftPath, rightPath string,
) (bool, error) {
	switch result {
	case ComparisonMatch:
		if err := a.sink.OnMatch(leftEntry, rightEntry); err != nil {
			return false, err
		}
	case ComparisonLeftFirst:
		if leftEntry != nil {
			if err := a.sink.OnLeftOnly(leftEntry); err != nil {
				return false, err
			}
		}
	case ComparisonRightFirst:
		if rightEntry != nil {
			if err := a.sink.OnRightOnly(rightEntry); err != nil {
				return false, err
			}
		}
	}
	return true, nil
}

func (a *sinkCallbackAdapter) OnLeftOnly(entry BinaryEntryInterface, path string) (bool, error) {
	if err := a.sink.OnLeftOnly(entry); err != nil {
		return false, err
	}
	return true, nil
}

func (a *sinkCallbackAdapter) OnRightOnly(entry BinaryEntryInterface, path string) (bool, error) {
	if err := a.sink.OnRightOnly(entry); err != nil {
		return false, err
	}
	return true, nil
}

func (a *sinkCallbackAdapter) OnComplete(err error) error {
	return a.sink.Close()
}

func (a *sinkCallbackAdapter) SubmitAndOrWriteHash(entry BinaryEntryInterface, operation string) error {
	return nil // Not used — sink handles routing internally
}
