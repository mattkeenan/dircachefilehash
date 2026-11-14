package dircachefilehash

import (
	"context"
	"testing"
	"time"
)

// TestHashPool_CancelAbandonsBlockedWorker is the defect-1 regression (SC1). It
// parks a hash worker inside the pre-read hook on a test-controlled release
// channel — NOT ctx — simulating an uninterruptible/slow read() the worker
// cannot break out of (ctx is only checked between reads). On cancellation the
// pipeline must stop *waiting* on that worker and return promptly; on pre-fix
// code (unconditional wg.Wait() in hashPool.Run) it would hang here forever.
//
// Bounded by a timeout so a regression fails fast rather than wedging CI. Run
// under -race too: the fix leaves hp.output open on cancel, and -race +
// send-on-closed is exactly what would catch a mis-implementation that closed
// it while a late worker still selects on its send.
func TestHashPool_CancelAbandonsBlockedWorker(t *testing.T) {
	ms := seedMainRepo(t)
	writeFile(t, ms.RootDir, "z.txt", "zulu\n") // new path → always hashed

	entered := make(chan struct{}) // closed once the worker is parked
	release := make(chan struct{}) // test releases the parked worker at the end

	var once bool
	withHashPreReadHook(t, func(relPath string) {
		if relPath == "z.txt" && !once {
			once = true
			close(entered)
			<-release // block on a channel the worker cannot escape via ctx
		}
	})

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() { done <- runUpdate(ctx, ms, ms.scanRun(), map[string]string{}) }()

	<-entered // worker is now parked inside the hook
	cancel()  // first Ctrl-C equivalent

	select {
	case err := <-done:
		_ = err // a cancellation error is expected; only promptness is under test
		// Returned promptly — defect 1 fixed. The abandoned worker is still
		// blocked on release; free it so it exits cleanly (no leaked goroutine
		// for -race or subsequent tests).
		close(release)
	case <-time.After(2 * time.Second):
		close(release) // unblock before failing so the goroutine can drain
		t.Fatal("pipeline hung on a blocked worker after cancel — defect 1 regressed")
	}
}
