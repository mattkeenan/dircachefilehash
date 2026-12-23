package dircachefilehash

import (
	"context"
	"fmt"
	"sync/atomic"
)

// reorderLimit is the most entries that may be between Reserve and the
// writer at once, about 32 MiB of them. Without it, one long hash lets the
// scan pile up the rest of the repository in memory. Only tests assign it.
var reorderLimit uint64 = 65536

// reorderBuffer receives PipelineEntry values from two input channels
// (bypass and hashed) and emits them in strict SeqNum order to the output
// channel. It also gives out the sequence numbers, and so holds the scan
// back while limit entries are waiting.
//
// Run is one goroutine and the caller of Reserve is another. They share
// only nextSeqNum and room; Run reads reserved once its inputs are closed,
// which comes after the last Reserve.
type reorderBuffer struct {
	pending    map[uint64]*PipelineEntry
	nextSeqNum atomic.Uint64 // also the number of entries passed on
	output     chan<- *PipelineEntry

	limit    uint64
	reserved uint64        // the next sequence number to give out
	room     chan struct{} // holds one signal: nextSeqNum has gone up
}

// newReorderBuffer creates a reorder buffer that writes to output.
// The caller must close output only after Run returns.
func newReorderBuffer(output chan<- *PipelineEntry) *reorderBuffer {
	return &reorderBuffer{
		pending: make(map[uint64]*PipelineEntry),
		output:  output,
		limit:   reorderLimit,
		room:    make(chan struct{}, 1),
	}
}

// Reserve waits until fewer than limit entries are on their way through the
// pipeline, then gives out the next sequence number. The entry must be sent
// before the next call, or the buffer waits for it for ever. For use by the
// comparison goroutine only.
func (rb *reorderBuffer) Reserve(ctx context.Context) (uint64, error) {
	for rb.reserved-rb.nextSeqNum.Load() >= rb.limit {
		select {
		case <-rb.room:
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	seq := rb.reserved
	rb.reserved++
	return seq, nil
}

// Run reads from bypassCh and hashedCh until both are closed (or ctx is
// cancelled), flushing entries to the output channel in strict SeqNum order.
// It closes the output channel before returning. A sequence number that was
// given out but never arrived is an error.
func (rb *reorderBuffer) Run(ctx context.Context, bypassCh, hashedCh <-chan *PipelineEntry) error {
	defer close(rb.output)

	for bypassCh != nil || hashedCh != nil {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case pe, ok := <-bypassCh:
			if !ok {
				bypassCh = nil
				continue
			}
			rb.pending[pe.SeqNum] = pe
			if err := rb.flush(ctx); err != nil {
				return err
			}

		case pe, ok := <-hashedCh:
			if !ok {
				hashedCh = nil
				continue
			}
			rb.pending[pe.SeqNum] = pe
			if err := rb.flush(ctx); err != nil {
				return err
			}
		}
	}

	return rb.Validate()
}

// flush sends all contiguous entries starting from nextSeqNum to the output
// channel. Returns on gap or context cancellation.
func (rb *reorderBuffer) flush(ctx context.Context) error {
	for {
		seq := rb.nextSeqNum.Load()
		pe, ok := rb.pending[seq]
		if !ok {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case rb.output <- pe:
		}
		delete(rb.pending, seq)
		rb.nextSeqNum.Add(1) // before the signal, or a woken scan could miss it
		select {
		case rb.room <- struct{}{}:
		default: // a signal is already waiting
		}
	}
}

// Validate checks that every sequence number given out has been passed on.
// Call it only once no more numbers will be given out.
func (rb *reorderBuffer) Validate() error {
	if passed := rb.nextSeqNum.Load(); passed != rb.reserved {
		return fmt.Errorf("reorder buffer passed on %d of %d entries (SeqNum %d never arrived)", passed, rb.reserved, passed)
	}
	return nil
}
