package dircachefilehash

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

// eventually polls cond until it holds, and fails the test after 10 seconds.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !cond(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}

// makeEntry creates a minimal PipelineEntry with the given sequence number.
func makeEntry(seq uint64) *PipelineEntry {
	return &PipelineEntry{SeqNum: seq, Operation: OpUnchanged}
}

// reserveSeqs takes n sequence numbers, as the sink does for n entries.
func reserveSeqs(t *testing.T, rb *reorderBuffer, n int) {
	t.Helper()
	for range n {
		if _, err := rb.Reserve(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReorderBufferInOrder(t *testing.T) {
	output := make(chan *PipelineEntry, 10)
	rb := newReorderBuffer(output)
	reserveSeqs(t, rb, 5)

	bypass := make(chan *PipelineEntry, 10)
	hashed := make(chan *PipelineEntry) // unused

	for i := range uint64(5) {
		bypass <- makeEntry(i)
	}
	close(bypass)
	close(hashed)

	err := rb.Run(context.Background(), bypass, hashed)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	for i := range uint64(5) {
		pe := <-output
		if pe.SeqNum != i {
			t.Errorf("expected SeqNum %d, got %d", i, pe.SeqNum)
		}
	}

	// Output should be closed
	_, ok := <-output
	if ok {
		t.Error("output channel should be closed")
	}
}

func TestReorderBufferOutOfOrder(t *testing.T) {
	output := make(chan *PipelineEntry, 10)
	rb := newReorderBuffer(output)
	reserveSeqs(t, rb, 5)

	bypass := make(chan *PipelineEntry, 10)
	hashed := make(chan *PipelineEntry, 10)

	// Send entries out of order across both channels
	hashed <- makeEntry(2)
	hashed <- makeEntry(4)
	bypass <- makeEntry(0)
	bypass <- makeEntry(1)
	hashed <- makeEntry(3)

	close(bypass)
	close(hashed)

	err := rb.Run(context.Background(), bypass, hashed)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	for i := range uint64(5) {
		pe := <-output
		if pe.SeqNum != i {
			t.Errorf("expected SeqNum %d, got %d", i, pe.SeqNum)
		}
	}
}

func TestReorderBufferMixedChannels(t *testing.T) {
	output := make(chan *PipelineEntry, 10)
	rb := newReorderBuffer(output)
	reserveSeqs(t, rb, 4)

	bypass := make(chan *PipelineEntry, 10)
	hashed := make(chan *PipelineEntry, 10)

	// Even numbers via bypass, odd via hashed
	bypass <- makeEntry(0)
	hashed <- makeEntry(1)
	bypass <- makeEntry(2)
	hashed <- makeEntry(3)

	close(bypass)
	close(hashed)

	err := rb.Run(context.Background(), bypass, hashed)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	for i := range uint64(4) {
		pe := <-output
		if pe.SeqNum != i {
			t.Errorf("expected SeqNum %d, got %d", i, pe.SeqNum)
		}
	}
}

func TestReorderBufferEmpty(t *testing.T) {
	output := make(chan *PipelineEntry, 10)
	rb := newReorderBuffer(output)

	bypass := make(chan *PipelineEntry)
	hashed := make(chan *PipelineEntry)
	close(bypass)
	close(hashed)

	err := rb.Run(context.Background(), bypass, hashed)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	_, ok := <-output
	if ok {
		t.Error("output channel should be closed for empty input")
	}
}

func TestReorderBufferContextCancellation(t *testing.T) {
	output := make(chan *PipelineEntry, 10)
	rb := newReorderBuffer(output)

	ctx, cancel := context.WithCancel(context.Background())

	// Create blocking channels (never receive)
	bypass := make(chan *PipelineEntry)
	hashed := make(chan *PipelineEntry)

	done := make(chan error, 1)
	go func() {
		done <- rb.Run(ctx, bypass, hashed)
	}()

	cancel()

	err := <-done
	if err != context.Canceled {
		t.Fatalf("expected context.Canceled, got: %v", err)
	}
}

// TC-4: a number that was given out but never arrives is an error, also when
// it is the last one and nothing waits behind it.
func TestReorderBufferValidate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		arrive  []uint64
		wantErr bool
	}{
		{"all arrive", []uint64{0, 1, 2}, false},
		{"middle missing", []uint64{0, 2}, true},
		{"last missing", []uint64{0, 1}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rb := newReorderBuffer(make(chan *PipelineEntry, 3))
			reserveSeqs(t, rb, 3)
			bypass := make(chan *PipelineEntry, 3)
			hashed := make(chan *PipelineEntry)
			for _, seq := range tc.arrive {
				bypass <- makeEntry(seq)
			}
			close(bypass)
			close(hashed)

			if err := rb.Run(t.Context(), bypass, hashed); (err != nil) != tc.wantErr {
				t.Errorf("Run error %v, want an error: %v", err, tc.wantErr)
			}
		})
	}
}

func TestReorderBufferLargeSequence(t *testing.T) {
	const n = 1000
	output := make(chan *PipelineEntry, n)
	rb := newReorderBuffer(output)
	reserveSeqs(t, rb, n)

	bypass := make(chan *PipelineEntry, n)
	hashed := make(chan *PipelineEntry)

	// Send in reverse order
	for i := n - 1; i >= 0; i-- {
		bypass <- makeEntry(uint64(i))
	}
	close(bypass)
	close(hashed)

	err := rb.Run(context.Background(), bypass, hashed)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	for i := range uint64(n) {
		pe := <-output
		if pe.SeqNum != i {
			t.Errorf("expected SeqNum %d, got %d", i, pe.SeqNum)
		}
	}

	if err := rb.Validate(); err != nil {
		t.Errorf("unexpected validation error: %v", err)
	}
}

// reserveAsync calls Reserve in a goroutine and returns its result channel.
func reserveAsync(ctx context.Context, rb *reorderBuffer) <-chan error {
	got := make(chan error, 1)
	go func() {
		_, err := rb.Reserve(ctx)
		got <- err
	}()
	return got
}

// TC-1, TC-2: a full buffer gives out no place until it has passed an entry
// on, and then gives one out at once, with the other entries still held.
func TestReorderBufferLimit(t *testing.T) {
	swapFn(t, &reorderLimit, uint64(3))
	synctest.Test(t, func(t *testing.T) {
		output := make(chan *PipelineEntry) // unbuffered: the test is the writer
		rb := newReorderBuffer(output)
		bypass := make(chan *PipelineEntry, 3)
		hashed := make(chan *PipelineEntry)
		reserveSeqs(t, rb, 3)

		done := make(chan error, 1)
		go func() { done <- rb.Run(t.Context(), bypass, hashed) }()
		bypass <- makeEntry(1)
		bypass <- makeEntry(2)
		bypass <- makeEntry(0)
		// Run now holds all three, and is blocked handing over the first.
		synctest.Wait()
		fourth := reserveAsync(t.Context(), rb)
		synctest.Wait()
		select {
		case err := <-fourth:
			t.Fatalf("Reserve returned (error %v) while three entries were waiting", err)
		default:
		}

		if pe := <-output; pe.SeqNum != 0 {
			t.Fatalf("SeqNum %d came first", pe.SeqNum)
		}
		// The writer takes nothing more until the scan has its place.
		if err := <-fourth; err != nil {
			t.Fatal(err)
		}

		bypass <- makeEntry(3)
		close(bypass)
		close(hashed)
		for want := uint64(1); want <= 3; want++ {
			if pe := <-output; pe.SeqNum != want {
				t.Errorf("SeqNum %d, want %d", pe.SeqNum, want)
			}
		}
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
}

// TC-3
func TestReorderBufferReserveCancelled(t *testing.T) {
	swapFn(t, &reorderLimit, uint64(1))
	synctest.Test(t, func(t *testing.T) {
		rb := newReorderBuffer(make(chan *PipelineEntry))
		reserveSeqs(t, rb, 1)
		ctx, cancel := context.WithCancel(t.Context())
		got := reserveAsync(ctx, rb)
		synctest.Wait()
		cancel()
		if err := <-got; err != context.Canceled {
			t.Errorf("Reserve returned %v, want context.Canceled", err)
		}
	})
}

// A cancel ends the sink's send to a stage that takes nothing more.
func TestScanWriteSinkSendCancelled(t *testing.T) {
	for _, hash := range []bool{true, false} {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			sink := newScanWriteSink(ctx, newReorderBuffer(nil), nil, scanWriteCanonical,
				make(chan *PipelineEntry), make(chan *PipelineEntry), nil)
			got := make(chan error, 1)
			go func() { got <- sink.emit(&PipelineEntry{NeedsHash: hash}) }()
			synctest.Wait()
			cancel()
			if err := <-got; err != context.Canceled {
				t.Errorf("hash %v: emit returned %v, want context.Canceled", hash, err)
			}
		})
	}
}
