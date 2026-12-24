package dircachefilehash

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"
)

func TestHashPoolBasic(t *testing.T) {
	// Create temp directory with a real file to hash
	testDir, err := os.MkdirTemp("", "hashpool-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(testDir) }()

	// Create a test file
	testFile := filepath.Join(testDir, "hello.txt")
	if err := os.WriteFile(testFile, []byte("hello world"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	// Create MetaStore
	ms := NewMetaStore(testDir, testDir)
	defer func() { _ = ms.Close() }()

	// Create a BEScanEntry for the test file
	info, err := os.Stat(testFile)
	if err != nil {
		t.Fatalf("failed to stat test file: %v", err)
	}
	var stat syscall.Stat_t
	if err := syscall.Stat(testFile, &stat); err != nil {
		t.Fatalf("failed to syscall.Stat: %v", err)
	}

	entry := NewBEScanEntry("hello.txt", info, &stat)

	// Set up channels
	input := make(chan *PipelineEntry, 1)
	output := make(chan *PipelineEntry, 1)
	pool := newHashPool(ms, ms.scanRun(), input, output, 2)

	// Send entry
	input <- &PipelineEntry{
		Entry:     entry,
		SeqNum:    0,
		Operation: OpNewFile,
		NeedsHash: true,
	}
	close(input)

	// Run pool
	if err := pool.Run(context.Background()); err != nil {
		t.Fatalf("hash pool run failed: %v", err)
	}

	// Read result
	pe := <-output
	if pe == nil {
		t.Fatal("expected output entry, got nil")
	}
	if pe.SeqNum != 0 {
		t.Errorf("expected SeqNum 0, got %d", pe.SeqNum)
	}

	// Verify hash was set
	hashType, err := pe.Entry.HashType()
	if err != nil {
		t.Fatalf("failed to get hash type: %v", err)
	}
	if hashType == 0 {
		t.Error("hash type should not be 0 after hashing")
	}

	hashStr, err := pe.Entry.HashString()
	if err != nil {
		t.Fatalf("failed to get hash string: %v", err)
	}
	if hashStr == "" {
		t.Error("hash string should not be empty after hashing")
	}
}

func TestHashPoolContextCancellation(t *testing.T) {
	testDir, err := os.MkdirTemp("", "hashpool-cancel-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(testDir) }()

	ms := NewMetaStore(testDir, testDir)
	defer func() { _ = ms.Close() }()

	input := make(chan *PipelineEntry)
	output := make(chan *PipelineEntry, 10)
	pool := newHashPool(ms, ms.scanRun(), input, output, 1)

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		done <- pool.Run(ctx)
	}()

	// Cancel immediately — worker should exit
	cancel()

	err = <-done
	if err != context.Canceled {
		t.Fatalf("expected context.Canceled, got: %v", err)
	}
}

func TestHashPoolMultipleFiles(t *testing.T) {
	testDir, err := os.MkdirTemp("", "hashpool-multi-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(testDir) }()

	ms := NewMetaStore(testDir, testDir)
	defer func() { _ = ms.Close() }()

	const nFiles = 10
	input := make(chan *PipelineEntry, nFiles)
	output := make(chan *PipelineEntry, nFiles)
	pool := newHashPool(ms, ms.scanRun(), input, output, 4)

	// Create files and entries
	for i := range nFiles {
		name := filepath.Join(testDir, fmt.Sprintf("file%d.txt", i))
		if err := os.WriteFile(name, fmt.Appendf(nil, "content %d", i), 0644); err != nil {
			t.Fatalf("failed to write file: %v", err)
		}
		info, _ := os.Stat(name)
		var stat syscall.Stat_t
		_ = syscall.Stat(name, &stat)

		entry := NewBEScanEntry(fmt.Sprintf("file%d.txt", i), info, &stat)
		input <- &PipelineEntry{
			Entry:     entry,
			SeqNum:    uint64(i),
			Operation: OpNewFile,
			NeedsHash: true,
		}
	}
	close(input)

	if err := pool.Run(context.Background()); err != nil {
		t.Fatalf("hash pool run failed: %v", err)
	}

	// Verify all entries came through with hashes
	seen := make(map[uint64]bool)
	for pe := range output {
		seen[pe.SeqNum] = true
		hashType, _ := pe.Entry.HashType()
		if hashType == 0 {
			t.Errorf("entry %d has no hash type", pe.SeqNum)
		}
	}

	if len(seen) != nFiles {
		t.Errorf("expected %d entries, got %d", nFiles, len(seen))
	}
}

func TestHashPoolClosesOutput(t *testing.T) {
	input := make(chan *PipelineEntry)
	output := make(chan *PipelineEntry, 10)

	testDir, _ := os.MkdirTemp("", "hashpool-close-*")
	defer func() { _ = os.RemoveAll(testDir) }()
	ms := NewMetaStore(testDir, testDir)
	defer func() { _ = ms.Close() }()

	pool := newHashPool(ms, ms.scanRun(), input, output, 1)
	close(input)

	if err := pool.Run(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Output should be closed
	select {
	case _, ok := <-output:
		if ok {
			t.Error("output should be closed")
		}
	case <-time.After(time.Second):
		t.Error("timed out waiting for output close")
	}
}

// TC-5: a buffer size that cannot be read is reported as such, not as the
// missing entries that it leads to.
func TestHashPoolBadBufferSize(t *testing.T) {
	ms := seedMainRepo(t)
	defer func() { _ = ms.Close() }()
	before := readBytes(t, ms.IndexFile)
	writeFile(t, ms.RootDir, "c.txt", "charlie\n")
	ms.config.ini.Section("performance").Key("hash_buffer").SetValue("nonsense")

	err := runUpdate(t.Context(), ms, ms.scanRun(), nil)
	if err == nil || !strings.Contains(err.Error(), "hash buffer size") {
		t.Errorf("error %v does not name the buffer size", err)
	}
	if string(readBytes(t, ms.IndexFile)) != string(before) {
		t.Error("main.idx changed")
	}
}

// cancelledHasher is interrupted in the middle of every hash.
type cancelledHasher struct{ cancel context.CancelFunc }

func (h cancelledHasher) HashOne(ctx context.Context, _ string, _ []byte) ([]byte, uint16, error) {
	h.cancel()
	return nil, 0, ctx.Err()
}

func (cancelledHasher) HashLink(*ScanRun, string) ([]byte, uint16, error) { return nil, 0, nil }
func (cancelledHasher) Close() error                                      { return nil }

// TC-11: an entry whose hash was cut short goes no further. A worker that
// chose between sending it and ending would do so at random, hence the
// repeats.
func TestHashPoolDropsCancelledHash(t *testing.T) {
	ms := seedMainRepo(t)
	defer func() { _ = ms.Close() }()
	info, err := os.Stat(filepath.Join(ms.RootDir, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for range 50 {
		ctx, cancel := context.WithCancel(t.Context())
		sr := ms.scanRun()
		sr.FileHasher = cancelledHasher{cancel}
		input := make(chan *PipelineEntry, 1)
		output := make(chan *PipelineEntry, 1)
		input <- &PipelineEntry{Entry: NewBEScanEntry("a.txt", info, info.Sys().(*syscall.Stat_t)), NeedsHash: true}

		before := runtime.NumGoroutine()
		if err := newHashPool(ms, sr, input, output, 1).Run(ctx); err != context.Canceled {
			t.Fatalf("Run returned %v, want context.Canceled", err)
		}
		eventually(t, "the worker to end", func() bool { return runtime.NumGoroutine() <= before })
		if len(output) > 0 {
			t.Fatal("an entry without a hash was passed on")
		}
	}
}

// A cancel ends a worker that waits to pass on a finished hash. The bubble
// deadlocks if the worker stays.
func TestHashPoolCancelledWhileSending(t *testing.T) {
	ms := seedMainRepo(t)
	defer func() { _ = ms.Close() }()
	info, err := os.Stat(filepath.Join(ms.RootDir, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		input := make(chan *PipelineEntry, 1)
		pe := &PipelineEntry{Entry: NewBEScanEntry("a.txt", info, info.Sys().(*syscall.Stat_t)), NeedsHash: true}
		input <- pe
		done := make(chan error, 1)
		go func() { done <- newHashPool(ms, ms.scanRun(), input, make(chan *PipelineEntry), 1).Run(ctx) }()
		synctest.Wait()
		if hashType, err := pe.Entry.HashType(); err != nil || hashType == 0 {
			t.Error("the worker is not waiting with a finished hash")
		}
		cancel()
		if err := <-done; err != context.Canceled {
			t.Errorf("Run returned %v, want context.Canceled", err)
		}
	})
}
