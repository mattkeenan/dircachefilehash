//go:build linux

package dircachefilehash

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// residentPages counts the pages of data mapped into this process, read
// from /proc/self/pagemap (bit 63: present). mincore is no use here: on a
// file mapping it reports page-cache residency, which MADV_DONTNEED leaves
// untouched.
func residentPages(t *testing.T, data []byte) int {
	t.Helper()
	if len(data) == 0 {
		return 0
	}
	f, err := os.Open("/proc/self/pagemap")
	if err != nil {
		t.Skipf("pagemap unavailable: %v", err)
	}
	defer func() { _ = f.Close() }()
	pg := uintptr(os.Getpagesize())
	start := uintptr(unsafe.Pointer(&data[0])) / pg
	n := (uintptr(len(data)) + pg - 1) / pg
	buf := make([]byte, n*8)
	if _, err := f.ReadAt(buf, int64(start*8)); err != nil { //nolint:gosec // G115: page index of a live mapping
		t.Fatalf("read pagemap: %v", err)
	}
	count := 0
	for i := range n {
		if binary.LittleEndian.Uint64(buf[i*8:])&(1<<63) != 0 {
			count++
		}
	}
	return count
}

// synthEntry serialises one entry through the production path.
func synthEntry(t *testing.T, path string, size int64, deleted bool) []byte {
	t.Helper()
	info := &mockFileInfo{name: filepath.Base(path), size: size, mode: 0o644, modTime: time.Unix(1700000000, 0)}
	st := &syscall.Stat_t{Ino: uint64(len(path)) + uint64(size), Mode: 0o100644, Mtim: syscall.Timespec{Sec: 1700000000}}
	e := NewBEScanEntry(path, info, st)
	h := make([]byte, HashSizeSHA1)
	copy(h, fmt.Sprintf("%020d", size))
	if err := e.SetHash(h, HashTypeSHA1); err != nil {
		t.Fatalf("set hash: %v", err)
	}
	if deleted {
		_ = e.SetDeleted(true)
	}
	b, err := NewEntrySerialiser().Serialise(e)
	if err != nil {
		t.Fatalf("serialise %q: %v", path, err)
	}
	return b
}

// writeIdx writes entries, in the order given, to path via TempIndexWriter.
func writeIdx(t *testing.T, ms *MetaStore, path string, entries [][]byte) {
	t.Helper()
	w, err := NewTempIndexWriter(ms, path)
	if err != nil {
		t.Fatalf("writer: %v", err)
	}
	if len(entries) > 0 {
		if err := w.WriteSerialised(entries); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
}

// bigSortedEntries returns n sorted entries of about 1 KiB each.
func bigSortedEntries(t *testing.T, n int) [][]byte {
	t.Helper()
	pad := strings.Repeat("x", 990)
	out := make([][]byte, n)
	for i := range out {
		out[i] = synthEntry(t, fmt.Sprintf("d%06d/%s", i, pad), int64(i), false)
	}
	return out
}

// TC-2: a clean index larger than three 8 MiB windows is not left
// resident by load (checksum and parse drop behind themselves).
func TestLoadLeavesMappingNonResident(t *testing.T) {
	dir := t.TempDir()
	ms := NewMetaStore(dir, dir)
	defer func() { _ = ms.Close() }()
	path := filepath.Join(dir, "big.idx")
	writeIdx(t, ms, path, bigSortedEntries(t, 26000))

	idx, err := ms.loadIndexShared(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(idx.File.Data) < 3*(8<<20) {
		t.Fatalf("fixture too small: %d bytes", len(idx.File.Data))
	}
	if got := residentPages(t, idx.File.Data); got > 1 {
		t.Errorf("%d pages resident after load, want <= 1", got)
	}
}
