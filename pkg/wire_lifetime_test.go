package dircachefilehash

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newServedWireClient(t *testing.T) *WireClient {
	t.Helper()
	ct, si, so := newPipePair()
	wait := runServer(t, &mockHandler{caps: &ServerCaps{WireVersion: WireVersion}}, si, so)
	client := NewWireClient(ct)
	t.Cleanup(func() { _ = client.Close(); _ = wait() })
	return client
}

// A context that ends after its request has been answered must leave the
// client open: the scan's context ends while the session is still in use.
func TestWireClientCancelAfterCall(t *testing.T) {
	client := newServedWireClient(t)
	for i := range 2000 {
		ctx, cancel := context.WithCancel(context.Background())
		_, err := client.ServerInfo(ctx)
		cancel()
		if err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}
}

func TestWireClientCancelWhileQueued(t *testing.T) {
	client := newServedWireClient(t)

	// Stand in for a request under way, so that the context ends in the queue.
	client.mu.Lock()
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { _, err := client.ServerInfo(ctx); errCh <- err }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	client.mu.Unlock()

	if err := <-errCh; !errors.Is(err, context.Canceled) {
		t.Errorf("queued call: %v, want context.Canceled", err)
	}
	if _, err := client.ServerInfo(context.Background()); err != nil {
		t.Errorf("next call: %v", err)
	}
}

// Both processes ignore the end of their input, so only a kill ends them.
// One client is closed directly, the other after a cancelled call has begun
// to close it; they close together to wait out the grace period only once.
func TestWireClientEndsStuckSSH(t *testing.T) {
	withIsolatedHome(t)
	installSSHScript(t, "exec sleep 60")
	uri := RepoURI{Scheme: "ssh", Host: "h", Path: "/x"}

	var transports [2]*sshTransport
	var clients [2]*WireClient
	for i := range clients {
		tr, err := dialSSH(uri, []string{"dcfh"})
		if err != nil {
			t.Fatal(err)
		}
		transports[i], clients[i] = tr, NewWireClient(tr)
	}

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(100*time.Millisecond, cancel)
	start := time.Now()
	if _, err := clients[0].ServerInfo(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled call: %v, want context.Canceled", err)
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("cancelled call took %v", took)
	}
	if _, err := clients[0].ServerInfo(context.Background()); err == nil {
		t.Error("call after a cancelled one reported success")
	}

	start = time.Now()
	closed := make(chan int, len(clients))
	for i, c := range clients {
		go func() { _ = c.Close(); closed <- i }()
	}
	for range clients {
		i := <-closed
		if took := time.Since(start); took > 5*time.Second {
			t.Errorf("client %d: Close took %v", i, took)
		}
		if transports[i].cmd.ProcessState == nil {
			t.Errorf("client %d: Close returned before ssh had ended", i)
		}
	}
}

func TestWireSessionEndedContextStartsNoSSH(t *testing.T) {
	withIsolatedHome(t)
	stash := installFakeSSH(t, 0)
	sess := &wireSession{uri: RepoURI{Scheme: "ssh", Host: "h", Path: "/x"}}
	defer func() { _ = sess.Close() }()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := sess.Client(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("Client: %v, want context.Canceled", err)
	}
	_ = sess.Close()
	if _, err := os.Stat(stash); err == nil {
		t.Error("ssh was started")
	}
}

const wireServerChildEnv = "DCFH_TEST_WIRE_SERVER_CHILD"

// The stand-in ssh gives its command line to a shell, as sshd does, so the
// root's name must arrive unchanged. There, dcfh is this binary re-executed,
// serving its working directory (see TestDiffResultOutlivesClose for why no
// path is passed). It execs, so a kill ends the session as with real ssh.
func TestWireRepoOverSSHProcess(t *testing.T) {
	ctx := context.Background()
	if _, ok := os.LookupEnv(wireServerChildEnv); ok {
		h, err := NewRemoteHandler(".", "")
		if err == nil {
			err = ServeWire(ctx, os.Stdin, os.Stdout, h)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(3)
		}
		os.Exit(0)
	}

	root := filepath.Join(t.TempDir(), `it\'s a $(exit 1); name!`)
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	const files = 50
	for i := range files {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("f%03d", i)), []byte{byte(i)}, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	withIsolatedHome(t)
	t.Setenv(wireServerChildEnv, "1")
	installSSHScript(t, fmt.Sprintf(`while [ "$1" != -- ]; do shift; done
shift
dcfh() { cd "$2" && exec %q -test.run='^TestWireRepoOverSSHProcess$'; }
eval "$*"`, os.Args[0]))

	repo, err := createWireRepo(ctx, filepath.Join(t.TempDir(), "audit.dcfh"), RepoURI{Scheme: "ssh", Host: "fixture", Path: root})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = repo.Close() }()

	upd, err := repo.Apply(ctx, ApplyRequest{})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if upd.FileCount != files {
		t.Errorf("FileCount = %d, want %d", upd.FileCount, files)
	}
	if n := countHashed(t, repo.ms); n != files {
		t.Errorf("%d files have a hash, want %d", n, files)
	}
	diff, err := repo.Diff(ctx, DiffRequest{})
	if err != nil {
		t.Fatalf("Diff on the same repository: %v", err)
	}
	if n := len(diff.Added) + len(diff.Modified) + len(diff.Deleted); n != 0 {
		t.Errorf("%d changes reported on an unchanged tree", n)
	}
}

func countHashed(t *testing.T, ms *MetaStore) (n int) {
	t.Helper()
	err := IterateIndexFile(ms.IndexFile, func(e *EntryInfo, _ string) bool {
		if strings.Trim(e.HashStr, "0") != "" {
			n++
		}
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}
