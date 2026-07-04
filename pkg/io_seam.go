package dircachefilehash

import (
	"os"
	"sync/atomic"
)

// Fault-injection seams for failure-path tests. These wrap the os-level
// primitives on the atomic index-replacement path and a pre-hash hook on the
// scan pipeline. They default to the real function (or nil) and are INERT in
// production. INVARIANT: never assigned outside _test.go — a production
// assignment would turn these into a runtime index-write override vector.
var (
	fsRename   = os.Rename       // func(old, new string) error
	fsOpenFile = os.OpenFile     // func(name string, flag int, perm os.FileMode) (*os.File, error)
	fsSync     = (*os.File).Sync // method expression: func(*os.File) error
)

// hashPreReadHook, when set, is invoked by hashEntry just before the file is
// read, with the entry's relative path. Test-only injection point (unset in
// production); used to mutate a file deterministically between scan and hash.
//
// Stored atomically (unlike the fs* seams above) because a hash worker may be
// abandoned on cancel — hashPool.Run stops joining workers once ctx is
// cancelled, so a late worker can loop back and read this seam concurrently
// with a test's teardown that restores it. Plain-var access would then be a
// data race under -race even though production never assigns it. The fs* seams
// need no such treatment: they sit on the write/rename stage, which is always
// joined before Run returns.
var hashPreReadHook atomic.Pointer[func(relPath string)]
