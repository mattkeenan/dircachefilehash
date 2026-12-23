//go:build linux

package dircachefilehash

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// loadFixture writes entries to a fresh index and loads it via the memo.
func loadFixture(t *testing.T, entries [][]byte) *Index {
	t.Helper()
	dir := t.TempDir()
	ms := NewMetaStore(dir, dir)
	t.Cleanup(func() { _ = ms.Close() })
	path := filepath.Join(dir, fmt.Sprintf("f%d.idx", len(entries)))
	writeIdx(t, ms, path, entries)
	idx, err := ms.loadIndexShared(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return idx
}

type drained struct {
	path  string
	bytes []byte
}

func drain(t *testing.T, it BinaryEntryIterator) []drained {
	t.Helper()
	var out []drained
	for {
		e, err := it.Next()
		if err != nil {
			t.Fatalf("next: %v", err)
		}
		if e == nil {
			return out
		}
		p, err := e.RelativePath()
		if err != nil {
			t.Fatalf("path: %v", err)
		}
		b, err := NewEntrySerialiser().Serialise(e)
		if err != nil {
			t.Fatalf("serialise %q: %v", p, err)
		}
		if it.CurrentPath() != p {
			t.Errorf("CurrentPath %q, want %q", it.CurrentPath(), p)
		}
		out = append(out, drained{p, b})
	}
}

func equalDrained(t *testing.T, got, want []drained) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%d entries, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i].path != want[i].path || !bytes.Equal(got[i].bytes, want[i].bytes) {
			t.Errorf("entry %d: got %q, want %q (bytes equal %v)", i, got[i].path, want[i].path, bytes.Equal(got[i].bytes, want[i].bytes))
		}
	}
}

// TC-5: the sorted view yields what the skiplist iterator yields,
// including paths of 255 and >256 bytes and an empty path.
func TestSortedRefsIteratorParity(t *testing.T) {
	paths := []string{"", "a", "b/" + strings.Repeat("c", 253), "b/" + strings.Repeat("c", 300), "z"}
	entries := make([][]byte, len(paths))
	for i, p := range paths {
		entries[i] = synthEntry(t, p, int64(i), i == 3)
	}
	idx := loadFixture(t, entries)
	if !idx.Sorted {
		t.Fatal("fixture not Sorted")
	}
	ctx := context.Background()
	got := drain(t, newSortedRefsIterator(ctx, idx, "s"))
	want := drain(t, NewBinaryEntrySkiplistIterator(ctx, buildSkiplistFromRefs(idx.Refs, MainContext), "sl"))
	equalDrained(t, got, want)
	if len(got[3].path) != 302 {
		t.Errorf("long path truncated to %d bytes", len(got[3].path))
	}
}

// Pages read again behind the reader go at its next drop, and do not stay.
func TestSortedRefsIteratorDropsReturnedPages(t *testing.T) {
	idx := loadFixture(t, bigSortedEntries(t, 26000))
	it := newSortedRefsIterator(t.Context(), idx, "s")
	defer func() { _ = it.Close() }()
	start := idx.File.Data[:dropWindow/2]
	readTo := func(offset int) {
		t.Helper()
		for it.pos < len(idx.Refs) && idx.Refs[it.pos].Offset < offset {
			if _, err := it.Next(); err != nil {
				t.Fatal(err)
			}
		}
	}

	readTo(2*dropWindow + dropWindow/2)
	if got := residentPages(t, start); got != 0 {
		t.Fatalf("%d pages at the start resident after the first drop", got)
	}
	_ = bytes.Count(start, []byte{0}) // a late write reads its entries again
	if residentPages(t, start) == 0 {
		t.Fatal("reading brought no page back")
	}
	readTo(3*dropWindow + dropWindow/8)
	if got := residentPages(t, start); got != 0 {
		t.Errorf("%d pages at the start still resident after the second drop", got)
	}
}

// TC-6
func TestSortedRefsIteratorDropAndClose(t *testing.T) {
	idx := loadFixture(t, bigSortedEntries(t, 26000))
	it := newSortedRefsIterator(context.Background(), idx, "s")
	half := len(idx.Refs) / 2
	for range half {
		if _, err := it.Next(); err != nil {
			t.Fatal(err)
		}
	}
	// Behind the cursor only the 8 MiB lag (plus a window not yet dropped)
	// may be resident; the file is ~26 MiB, so half is ~13 MiB.
	if got, limit := residentPages(t, idx.File.Data), 2*dropWindow/4096+32; got > limit {
		t.Errorf("%d pages resident mid-iteration, want <= %d", got, limit)
	}
	if err := it.Close(); err != nil {
		t.Fatal(err)
	}
	if got := residentPages(t, idx.File.Data); got > 1 {
		t.Errorf("%d pages resident after Close", got)
	}
	if err := it.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
	if it.HasNext() {
		t.Error("HasNext after Close")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := newSortedRefsIterator(ctx, idx, "s").Next(); err == nil || !strings.Contains(err.Error(), "iteration interrupted") {
		t.Errorf("cancelled ctx: err %v", err)
	}
}

type spec struct {
	path    string
	size    int64
	deleted bool
}

func specEntries(t *testing.T, specs []spec) [][]byte {
	out := make([][]byte, len(specs))
	for i, s := range specs {
		out[i] = synthEntry(t, s.path, s.size, s.deleted)
	}
	return out
}

// TC-7: mergeIterator equals skiplist Merge(MergeTheirs).
func TestMergeIteratorMatchesSkiplistMerge(t *testing.T) {
	cases := []struct {
		name          string
		base, overlay []spec
	}{
		{"disjoint", []spec{{"a", 1, false}, {"c", 3, false}}, []spec{{"b", 2, false}, {"d", 4, false}}},
		{"overlay only", nil, []spec{{"a", 1, false}}},
		{"base only", []spec{{"a", 1, false}}, nil},
		{"override", []spec{{"a", 1, false}, {"b", 2, false}}, []spec{{"b", 20, false}}},
		{"tombstone", []spec{{"a", 1, false}, {"b", 2, false}}, []spec{{"a", 1, true}}},
		{"both empty", nil, nil},
		{"interleaved", []spec{{"a", 1, false}, {"b", 2, false}, {"d", 4, false}}, []spec{{"b", 9, true}, {"c", 3, false}, {"e", 5, false}}},
	}
	ctx := context.Background()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := loadFixture(t, specEntries(t, tc.base))
			over := loadFixture(t, specEntries(t, tc.overlay))

			got := drain(t, newMergeIterator(newSortedRefsIterator(ctx, base, "b"),
				NewBinaryEntrySkiplistIterator(ctx, buildSkiplistFromRefs(over.Refs, CacheContext), "o"), "m"))

			oracle := buildSkiplistFromRefs(base.Refs, MainContext)
			if err := oracle.Merge(buildSkiplistFromRefs(over.Refs, CacheContext), MergeTheirs); err != nil {
				t.Fatal(err)
			}
			equalDrained(t, got, drain(t, NewBinaryEntrySkiplistIterator(ctx, oracle, "oracle")))
		})
	}
}

// sliceIter is a scripted BinaryEntryIterator for contract tests.
type sliceIter struct {
	iteratorBase
	entries  []BinaryEntryInterface
	failAt   int // index at which Next fails; -1 for never
	closes   int
	closeErr error
}

func (s *sliceIter) Next() (BinaryEntryInterface, error) {
	if s.failAt == 0 {
		return nil, errors.New("boom " + s.name)
	}
	s.failAt--
	if len(s.entries) == 0 {
		s.exhausted = true
		return nil, nil
	}
	e := s.entries[0]
	s.entries = s.entries[1:]
	return e, nil
}

func (s *sliceIter) HasNext() bool { return len(s.entries) > 0 }
func (s *sliceIter) Close() error  { s.closes++; return s.closeErr }

// TC-8
func TestMergeIteratorContract(t *testing.T) {
	idx := loadFixture(t, specEntries(t, []spec{{"a", 1, false}, {"b", 2, false}}))
	ent := func(i int) BinaryEntryInterface { return NewBESkiplistEntry(idx.Refs[i], nil) }

	t.Run("HasNext with look-ahead held", func(t *testing.T) {
		base := &sliceIter{iteratorBase: iteratorBase{name: "b"}, entries: []BinaryEntryInterface{ent(1)}, failAt: -1}
		over := &sliceIter{iteratorBase: iteratorBase{name: "o"}, entries: []BinaryEntryInterface{ent(0)}, failAt: -1}
		m := newMergeIterator(base, over, "m")
		if !m.HasNext() {
			t.Fatal("HasNext false at start")
		}
		if e, _ := m.Next(); e == nil {
			t.Fatal("first Next nil")
		}
		// Both sources are now drained; b is held as a look-ahead.
		if base.HasNext() || over.HasNext() || !m.HasNext() {
			t.Fatal("HasNext must report the held look-ahead")
		}
		if e, _ := m.Next(); e == nil {
			t.Fatal("second Next nil")
		}
		if m.HasNext() {
			t.Error("HasNext true when exhausted")
		}
		if e, err := m.Next(); e != nil || err != nil {
			t.Errorf("exhausted Next = %v, %v", e, err)
		}
	})

	for _, side := range []string{"base", "overlay"} {
		t.Run("sticky error from "+side, func(t *testing.T) {
			base := &sliceIter{iteratorBase: iteratorBase{name: "b"}, failAt: -1}
			over := &sliceIter{iteratorBase: iteratorBase{name: "o"}, failAt: -1}
			if side == "base" {
				base.failAt = 0
			} else {
				over.failAt = 0
			}
			m := newMergeIterator(base, over, "m")
			_, err1 := m.Next()
			_, err2 := m.Next()
			if err1 == nil || err1 != err2 {
				t.Errorf("errors %v, %v: want the same error twice", err1, err2)
			}
			if m.HasNext() {
				t.Error("HasNext after error")
			}
		})
	}

	t.Run("Close", func(t *testing.T) {
		first := errors.New("first")
		base := &sliceIter{iteratorBase: iteratorBase{name: "b"}, failAt: -1, closeErr: first}
		over := &sliceIter{iteratorBase: iteratorBase{name: "o"}, failAt: -1, closeErr: errors.New("second")}
		m := newMergeIterator(base, over, "m")
		if err := m.Close(); err != first {
			t.Errorf("Close = %v, want first error", err)
		}
		if err := m.Close(); err != nil {
			t.Errorf("second Close = %v", err)
		}
		if base.closes != 1 || over.closes != 1 {
			t.Errorf("closes base=%d overlay=%d, want 1 each", base.closes, over.closes)
		}
	})
}
