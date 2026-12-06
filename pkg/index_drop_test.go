//go:build linux

package dircachefilehash

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/unix"
)

var touchSink byte

// mapTouched maps a temp file of size bytes and faults every page in.
func mapTouched(t *testing.T, size int) (*mmapIndexFile, []byte) {
	t.Helper()
	want := bytes.Repeat([]byte("0123456789abcdef"), size/16+1)[:size]
	path := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(path, want, 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path) //nolint:gosec // G304: test temp file
	if err != nil {
		t.Fatal(err)
	}
	data, err := unix.Mmap(int(f.Fd()), 0, size, unix.PROT_READ, unix.MAP_PRIVATE) //nolint:gosec // G115: test fd
	if err != nil {
		t.Fatal(err)
	}
	mif := &mmapIndexFile{File: f, Data: data, Size: size, mapped: true}
	t.Cleanup(func() { _ = mif.Cleanup() })
	for i := 0; i < size; i += os.Getpagesize() {
		touchSink += data[i]
	}
	return mif, want
}

// TC-1
func TestDropPages(t *testing.T) {
	size := 4<<20 + 123
	mif, want := mapTouched(t, size)
	pages := (size + os.Getpagesize() - 1) / os.Getpagesize()
	if got := residentPages(t, mif.Data); got != pages {
		t.Fatalf("precondition: %d/%d pages resident", got, pages)
	}

	mid := mif.dropPages(0, 1<<20+777) // ends off a page boundary
	if mid%os.Getpagesize() != 0 || mid > 1<<20+777 {
		t.Errorf("returned end %d not the page-aligned end", mid)
	}
	end := mif.dropPages(mid, size)
	if end != size/os.Getpagesize()*os.Getpagesize() {
		t.Errorf("returned end %d", end)
	}
	if got := residentPages(t, mif.Data); got != 1 {
		t.Errorf("%d pages resident, want only the final partial page", got)
	}
	if !bytes.Equal(mif.Data, want) {
		t.Error("bytes changed after drop")
	}

	// Out-of-range offsets clamp rather than panic.
	mif.dropPages(-5, size*2)
	mif.dropPages(size*2, -1)
}

func TestDropPagesNoOps(t *testing.T) {
	heap := &mmapIndexFile{Data: make([]byte, 1<<20), heapBacked: true}
	if got := heap.dropPages(0, 1<<20); got != 0 {
		t.Errorf("heap file: returned %d, want from", got)
	}

	mif, _ := mapTouched(t, 1<<20)
	mif.mapped = false
	if got := mif.dropPages(0, 1<<20); got != 0 || residentPages(t, mif.Data) == 0 {
		t.Error("unmapped flag: pages dropped")
	}
	mif.mapped = true
	if err := mif.Cleanup(); err != nil {
		t.Fatal(err)
	}
	if got := mif.dropPages(0, 1<<20); got != 0 {
		t.Errorf("after Cleanup: returned %d", got)
	}
}

// corruptAt rewrites path with fn applied to its bytes.
func corruptAt(t *testing.T, path string, fn func([]byte) []byte) {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // G304: test temp file
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, fn(b), 0o600); err != nil {
		t.Fatal(err)
	}
}

func clearClean(b []byte) []byte {
	h := (*indexHeader)(unsafe.Pointer(&b[0]))
	h.Flags &^= IndexFlagClean
	return b
}

// TC-3: corruption beyond the first drop window still fails the load,
// with the same error as before windowed validation.
func TestLoadLateCorruption(t *testing.T) {
	const n = 12000 // ~12 MiB, so offset 10 MiB is past the first window
	late := 10 << 20
	cases := []struct {
		name    string
		clean   bool
		corrupt func([]byte) []byte
		want    string
	}{
		{"checksum", true, func(b []byte) []byte { b[late] ^= 0xff; return b }, "checksum verification failed"},
		{"trailing size (clean)", true, func(b []byte) []byte { return append(b, make([]byte, 8)...) }, "checksum verification failed"},
		{"broken chain", false, func(b []byte) []byte {
			// Zero the Size of the entry nearest the late offset.
			e := HeaderSize + (late-HeaderSize)/len(synthEntry(t, entryPath(0), 0, false))*len(synthEntry(t, entryPath(0), 0, false))
			ent := (*binaryEntry)(unsafe.Pointer(&b[e]))
			ent.Size = 0
			return b
		}, "entry"},
		{"trailing size (unclean)", false, func(b []byte) []byte { return append(b, make([]byte, 8)...) }, "data size mismatch"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			ms := NewMetaStore(dir, dir)
			defer func() { _ = ms.Close() }()
			path := filepath.Join(dir, "x.idx")
			entries := make([][]byte, n)
			for i := range entries {
				entries[i] = synthEntry(t, entryPath(i), int64(i), false)
			}
			writeIdx(t, ms, path, entries)
			corruptAt(t, path, func(b []byte) []byte {
				if !tc.clean {
					b = clearClean(b)
				}
				return tc.corrupt(b)
			})
			_, err := ms.loadIndexShared(path)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err %v, want %q", err, tc.want)
			}
		})
	}
}

// entryPath gives fixed-length paths so every entry has the same size.
func entryPath(i int) string {
	return fmt.Sprintf("d%06d/%s", i, strings.Repeat("x", 990))
}

// TC-4
func TestIndexSorted(t *testing.T) {
	long := strings.Repeat("p", 255)
	cases := []struct {
		name  string
		paths []string
		want  bool
	}{
		{"empty", nil, true},
		{"sorted", []string{"a", "b/c", "b/d", "c"}, true},
		{"out of order", []string{"a", "c", "b"}, false},
		{"duplicate", []string{"a", "b", "b", "c"}, false},
		{"long prefix", []string{long[:200], long, long + "/q"}, true},
		{"long reversed", []string{long, long[:200]}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			ms := NewMetaStore(dir, dir)
			defer func() { _ = ms.Close() }()
			if tc.want && !sort.StringsAreSorted(tc.paths) {
				t.Fatal("fixture: sorted case not sorted")
			}
			entries := make([][]byte, len(tc.paths))
			for i, p := range tc.paths {
				entries[i] = synthEntry(t, p, int64(i), false)
			}
			path := filepath.Join(dir, "x.idx")
			writeIdx(t, ms, path, entries)
			idx, err := ms.loadIndexShared(path)
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if idx.Sorted != tc.want {
				t.Errorf("Sorted = %v, want %v", idx.Sorted, tc.want)
			}
		})
	}
}
