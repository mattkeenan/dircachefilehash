package dircachefilehash

import (
	"context"
	"fmt"
	"math"
	"strings"
)

// sortedRefsIterator streams the entries of an Index in the order in which they
// are stored, avoiding a skiplist build. Who needs them in path order has to
// check Index.Sorted. It drops mapping pages behind
// its cursor and the whole mapping on Close; a later access to an entry
// already yielded refaults it from the file (see dropPages).
type sortedRefsIterator struct {
	iteratorBase
	ctx     context.Context
	idx     *Index
	pos     int
	dropped int
}

func newSortedRefsIterator(ctx context.Context, idx *Index, name string) *sortedRefsIterator {
	return &sortedRefsIterator{
		iteratorBase: iteratorBase{name: name, exhausted: len(idx.Refs) == 0},
		ctx:          ctx,
		idx:          idx,
	}
}

func (it *sortedRefsIterator) Next() (BinaryEntryInterface, error) {
	if err := it.checkClosed(); err != nil {
		return nil, err
	}
	select {
	case <-it.ctx.Done():
		it.markExhausted()
		return nil, fmt.Errorf("iteration interrupted: %w", it.ctx.Err())
	default:
	}
	if it.pos >= len(it.idx.Refs) {
		it.markExhausted()
		return nil, nil
	}

	ref := it.idx.Refs[it.pos]
	it.pos++
	if it.pos == len(it.idx.Refs) {
		it.exhausted = true
	}

	if ref.IndexFile != nil {
		if behind := ref.IndexFile.headerSize + ref.Offset - dropWindow; behind-it.dropped >= dropWindow {
			// From 0, not from the last drop: entries that waited behind a
			// long hash are written late, and bring dropped pages back.
			it.dropped = ref.IndexFile.dropPages(0, behind)
		}
	}

	// BESkiplistEntry rather than BEIndexFileMmapEntry: the latter's path
	// accessor truncates paths of 256 bytes or more. Its skiplist is only
	// used by GetContext, which this pipeline never calls.
	entry := NewBESkiplistEntry(ref, nil)
	it.updateCurrentPathFromInterface(entry)
	return entry, nil
}

func (it *sortedRefsIterator) Close() error {
	if !it.closed && it.idx.File != nil {
		it.idx.File.dropPages(0, math.MaxInt)
	}
	it.markClosed()
	return nil
}

// mergeIterator overlays one sorted iterator on another: on equal paths
// the overlay entry (tombstones included) replaces the base entry, as
// skiplistWrapper.Merge(MergeTheirs) does.
type mergeIterator struct {
	iteratorBase
	base, overlay BinaryEntryIterator
	baseNext      BinaryEntryInterface
	overNext      BinaryEntryInterface
	basePath      string
	overPath      string
	err           error
}

func newMergeIterator(base, overlay BinaryEntryIterator, name string) *mergeIterator {
	return &mergeIterator{iteratorBase: iteratorBase{name: name}, base: base, overlay: overlay}
}

// fill reads one look-ahead from src if none is held. A nil entry after
// the call means src is exhausted.
func fill(src BinaryEntryIterator, held *BinaryEntryInterface, path *string) error {
	if *held != nil {
		return nil
	}
	e, err := src.Next()
	if err != nil || e == nil {
		return err
	}
	p, err := e.RelativePath()
	if err != nil {
		return err
	}
	*held, *path = e, p
	return nil
}

func (m *mergeIterator) Next() (BinaryEntryInterface, error) {
	if m.err != nil {
		return nil, m.err
	}
	if err := m.checkClosed(); err != nil {
		return nil, err
	}
	if err := fill(m.base, &m.baseNext, &m.basePath); err != nil {
		return nil, m.fail(err)
	}
	if err := fill(m.overlay, &m.overNext, &m.overPath); err != nil {
		return nil, m.fail(err)
	}

	var out BinaryEntryInterface
	switch {
	case m.baseNext == nil && m.overNext == nil:
		m.markExhausted()
		return nil, nil
	case m.overNext == nil:
		out, m.baseNext = m.baseNext, nil
	case m.baseNext == nil:
		out, m.overNext = m.overNext, nil
	default:
		switch c := strings.Compare(m.basePath, m.overPath); {
		case c < 0:
			out, m.baseNext = m.baseNext, nil
		case c > 0:
			out, m.overNext = m.overNext, nil
		default:
			out, m.baseNext, m.overNext = m.overNext, nil, nil
		}
	}
	m.updateCurrentPathFromInterface(out)
	return out, nil
}

func (m *mergeIterator) fail(err error) error {
	m.err = err
	m.exhausted = true
	return err
}

func (m *mergeIterator) HasNext() bool {
	if m.err != nil || m.closed {
		return false
	}
	return m.baseNext != nil || m.overNext != nil || m.base.HasNext() || m.overlay.HasNext()
}

func (m *mergeIterator) Close() error {
	if m.closed {
		return nil
	}
	m.markClosed()
	err := m.base.Close()
	if oerr := m.overlay.Close(); err == nil {
		err = oerr
	}
	return err
}
