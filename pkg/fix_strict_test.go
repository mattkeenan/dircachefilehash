package dircachefilehash

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/mattkeenan/dircachefilehash/pkg/format"
)

// Tests of WarningsAsErrors, and of the checks that come before the backup.

var strictPaths = []string{"a.txt", "b.txt", "c.txt", "d.txt"}

// damages maps each way to lose entries to the two numbers of the message.
var damages = map[string]struct {
	damage   func(t *testing.T, subject string)
	message  string
	dataLeft bool
}{
	"path": {func(t *testing.T, subject string) { nullPath(t, subject, "b.txt") }, "read 3 of the 4 entries", false},
	"last path": {func(t *testing.T, subject string) { nullPath(t, subject, "d.txt") },
		"read 3 of the 4 entries", true},
	"size in the middle": {func(t *testing.T, subject string) { setEntrySize(t, subject, 1, 0) },
		"read 2 of the 4 entries", true},
	"size over the next": {func(t *testing.T, subject string) { setEntrySize(t, subject, 1, 2*strictEntrySize) },
		"read 3 of the 4 entries", false},
	"cut": {func(t *testing.T, subject string) {
		if err := os.Truncate(subject, HeaderSize+3*strictEntrySize); err != nil {
			t.Fatal(err)
		}
	}, "read 3 of the 4 entries", false},
	"count too high": {func(t *testing.T, subject string) { setEntryCount(t, subject, 5) }, "read 4 of the 5 entries", false},
	"count too low":  {func(t *testing.T, subject string) { setEntryCount(t, subject, 3) }, "read 3 of the 3 entries", true},
}

var strictEntrySize = int64(BESizeFromPathLen(len("a.txt")))

func setEntrySize(t *testing.T, subject string, i, size int64) {
	t.Helper()
	corruptAt(t, subject, func(data []byte) []byte {
		(*binaryEntry)(ptrAt(data, int(HeaderSize+i*strictEntrySize))).Size = format.RecordSize(size)
		return data
	})
}

func setEntryCount(t *testing.T, subject string, count uint32) {
	t.Helper()
	corruptAt(t, subject, func(data []byte) []byte {
		(*indexHeader)(ptrAt(data, 0)).EntryCount = count
		return data
	})
}

func strictCommands(t *testing.T) map[string]FixCommand {
	return map[string]FixCommand{
		"edit":   editCommand("uid", "7", "a.txt"),
		"append": appendCommand(t, "z.txt"),
		"remove": {Op: FixOpEntryRemove, Paths: []string{"a.txt"}},
	}
}

func strictRequest(cmds ...FixCommand) FixRequest {
	req := fixRequest(cmds...)
	req.Flags.WarningsAsErrors = true
	return req
}

// captureStd returns what fn prints on stdout and stderr.
func captureStd(t *testing.T, fn func()) (stdout, stderr string) {
	t.Helper()
	files := make([]*os.File, 2)
	for i := range files {
		f, err := os.CreateTemp(t.TempDir(), "out")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		files[i] = f
	}
	origOut, origErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = files[0], files[1]
	defer func() { os.Stdout, os.Stderr = origOut, origErr }()
	fn()
	return string(readBytes(t, files[0].Name())), string(readBytes(t, files[1].Name()))
}

// TC-1, TC-2 and the damaged indexes of TC-3.
func TestStrict_DamagedIndexIsRefused(t *testing.T) {
	commands := strictCommands(t)
	commands["edit without a match"] = editCommand("uid", "7", "none")
	commands["remove without a match"] = FixCommand{Op: FixOpEntryRemove, Paths: []string{"none"}}
	for damageName, d := range damages {
		for name, cmd := range commands {
			for _, dryRun := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/dry-run=%t", damageName, name, dryRun), func(t *testing.T) {
					metaDir, subject := fixSubject(t, strictPaths...)
					d.damage(t, subject)
					before := folderState(t, metaDir)
					req := strictRequest(cmd)
					req.DryRun = dryRun
					res, err := runFixRequest(subject, "", req)
					if err == nil {
						t.Fatal("expected an error")
					}
					for _, want := range []string{MainIndex, d.message, "not rewritten"} {
						if !strings.Contains(err.Error(), want) {
							t.Errorf("error %q lacks %q", err, want)
						}
					}
					if got := strings.Contains(err.Error(), "data is left"); got != d.dataLeft {
						t.Errorf("error %q says that data is left: %t, want %t", err, got, d.dataLeft)
					}
					if res.RepairsApplied != 0 {
						t.Errorf("%d repairs, want none", res.RepairsApplied)
					}
					assertFolder(t, metaDir, before)
				})
			}
		}
	}
}

func TestStrict_LimitKeepsItsError(t *testing.T) {
	for name, cmd := range strictCommands(t) {
		t.Run(name, func(t *testing.T) {
			_, subject := fixSubject(t)
			buildCorruptSubject(t, subject, unfixableEntryCap+1)
			if _, err := runFixRequest(subject, "", strictRequest(cmd)); err == nil || !strings.Contains(err.Error(), "too many unfixable entries") {
				t.Errorf("error = %v", err)
			}
		})
	}
}

func TestStrict_SoundIndex(t *testing.T) {
	for name, cmd := range strictCommands(t) {
		for _, inPlace := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/in-place=%t", name, inPlace), func(t *testing.T) {
				metaDir, strict := fixSubject(t, strictPaths...)
				_, plain := fixSubject(t, strictPaths...)
				original, before := readBytes(t, strict), folderState(t, metaDir)

				req := strictRequest(cmd)
				req.Flags.EditInPlace, req.Flags.Force = inPlace, inPlace
				req.DryRun = true
				if _, err := runFixRequest(strict, metaDir, req); err != nil {
					t.Fatalf("dry run: %v", err)
				}
				assertFolder(t, metaDir, before)

				req.DryRun = false
				if _, err := runFixRequest(strict, metaDir, req); err != nil {
					t.Fatal(err)
				}
				assertOneBackup(t, strict, original)

				req.Flags.WarningsAsErrors = false
				if _, err := runFixRequest(plain, "", req); err != nil {
					t.Fatal(err)
				}
				sameEntries(t, "strict", entriesOf(t, strict), entriesOf(t, plain))
			})
		}
	}
}

// TC-4.
func TestDefault_DamagedIndexWarns(t *testing.T) {
	for damageName, d := range damages {
		for name, cmd := range strictCommands(t) {
			for _, quiet := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/quiet=%t", damageName, name, quiet), func(t *testing.T) {
					_, subject := fixSubject(t, strictPaths...)
					d.damage(t, subject)
					original := readBytes(t, subject)
					req := fixRequest(cmd)
					req.Flags.Quiet = quiet
					var err error
					stdout, stderr := captureStd(t, func() { _, err = runFixRequest(subject, "", req) })
					if err != nil {
						t.Fatal(err)
					}
					assertOneBackup(t, subject, original)
					if quiet {
						if stdout+stderr != "" {
							t.Errorf("printed %q", stdout+stderr)
						}
						return
					}
					if !strings.Contains(stderr, "Warning: "+MainIndex+": ") || !strings.Contains(stderr, d.message) {
						t.Errorf("stderr %q lacks the warning", stderr)
					}
					if got := strings.Contains(stderr, "data is left"); got != d.dataLeft {
						t.Errorf("stderr %q says that data is left: %t, want %t", stderr, got, d.dataLeft)
					}
					if got := strings.Contains(stdout, "Removing entry: a.txt"); got != (name == "remove") {
						t.Errorf("stdout %q", stdout)
					}
				})
			}
		}
	}
}

// TC-3 and TC-5: what can be known before the write is refused before the
// backup, and in a strict dry run.
func TestRefusedBeforeTheBackup(t *testing.T) {
	unknownType := func(t *testing.T, subject string) {
		corruptAt(t, subject, func(data []byte) []byte {
			(*indexHeader)(ptrAt(data, 0)).ChecksumType = 99
			return data
		})
	}
	longInV3 := func(t *testing.T, subject string) {
		if err := os.WriteFile(subject, layV3Index(strings.Repeat("n", format.MaxPathLen+1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	check := func(t *testing.T, change func(t *testing.T, subject string), cmd FixCommand, want string) {
		t.Helper()
		for _, req := range []FixRequest{fixRequest(cmd), strictRequest(cmd)} {
			metaDir, subject := fixSubject(t, strictPaths...)
			if change != nil {
				change(t, subject)
			}
			before := folderState(t, metaDir)
			for _, dryRun := range []bool{false, true} {
				if dryRun && !req.Flags.WarningsAsErrors {
					continue
				}
				req.DryRun = dryRun
				if _, err := runFixRequest(subject, "", req); err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("dry run %t: error %.200v, want %q", dryRun, err, want)
				}
				assertFolder(t, metaDir, before)
			}
		}
	}
	for name, cmd := range strictCommands(t) {
		t.Run(name, func(t *testing.T) {
			check(t, unknownType, cmd, "unsupported checksum type")
		})
	}
	longPath := strings.Repeat("n", format.MaxPathLen+1)
	t.Run("version 3", func(t *testing.T) {
		check(t, longInV3, editCommand("uid", "7", longPath), "too long")
		check(t, longInV3, appendCommand(t, "z.txt"), "too long")
	})
	t.Run("long path", func(t *testing.T) { check(t, nil, appendCommand(t, longPath), "too long") })
	t.Run("json", func(t *testing.T) {
		check(t, nil, FixCommand{Op: FixOpEntryAppend, Value: `{"path":"z.txt"}`}, "hash is required")
	})
	t.Run("header json", func(t *testing.T) {
		check(t, nil, FixCommand{Op: FixOpHeaderEdit, Field: "json", Value: "{}"}, "not yet implemented")
	})
	t.Run("header field", func(t *testing.T) {
		check(t, nil, FixCommand{Op: FixOpHeaderEdit, Field: "bogus", Value: "1"}, "bogus")
	})
}

// TC-3: a strict dry run also looks for the place of the backup.
func TestStrict_DryRunLooksForTheBackupFolder(t *testing.T) {
	for name, cmd := range strictCommands(t) {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			subject := filepath.Join(dir, MainIndex)
			if found, err := BackupDir(subject); err == nil {
				t.Skipf("the real run would write its backup to %s", found)
			}
			buildSubject(t, subject, strictPaths...)
			before := folderState(t, dir)
			req := strictRequest(cmd)
			req.DryRun = true
			_, dryErr := runFixRequest(subject, "", req)
			assertFolder(t, dir, before)
			req.DryRun = false
			_, err := runFixRequest(subject, "", req)
			if err == nil || dryErr == nil || err.Error() != dryErr.Error() {
				t.Errorf("without a .dcfh folder: %v; as a dry run: %v", err, dryErr)
			}
			req.DryRun = true
			req.Backup = false
			if _, err := runFixRequest(subject, "", req); err != nil {
				t.Errorf("without a backup: %v", err)
			}
			assertFolder(t, dir, before)
		})
	}
}

// TC-6.
func TestStrict_EarlierCommandStaysDone(t *testing.T) {
	_, subject := fixSubject(t, strictPaths...)
	res, err := runFixRequest(subject, "", strictRequest(
		editCommand("uid", "7", "a.txt"),
		FixCommand{Op: FixOpEntryAppend, Value: "{}"}))
	if err == nil {
		t.Fatal("expected an error")
	}
	if res.RepairsApplied != 1 || rawEntriesOf(t, subject)[0].Entry.UID != 7 {
		t.Errorf("the first edit is not kept: %+v", *res)
	}
}

// TC-7.
func TestStrict_HasNoEffectElsewhere(t *testing.T) {
	t.Run("recovery", func(t *testing.T) {
		metaDir, subject := fixSubject(t, strictPaths...)
		nullPath(t, subject, "b.txt")
		req := strictRequest(FixCommand{Op: FixOpRecoveryRebuild})
		if _, err := runFixRequest(subject, metaDir, req); err != nil {
			t.Fatal(err)
		}
		if got := sortedPaths(entriesOf(t, subject)); !slices.Equal(got, []string{"a.txt", "c.txt", "d.txt"}) {
			t.Errorf("recovered %q", got)
		}
	})
	t.Run("header edit", func(t *testing.T) {
		dir := t.TempDir()
		subject := filepath.Join(dir, MainIndex)
		buildSubject(t, subject, strictPaths...)
		nullPath(t, subject, "b.txt")
		req := strictRequest(FixCommand{Op: FixOpHeaderEdit, Field: "flags", Value: "0"})
		req.DryRun = true
		if _, err := runFixRequest(subject, "", req); err != nil {
			t.Errorf("dry run: %v", err)
		}
		req.DryRun, req.Backup = false, false
		if _, err := runFixRequest(subject, "", req); err != nil {
			t.Error(err)
		}
	})
}

// TC-9: 96 bytes hold a header of version 2, not one of version 4.
func TestFix_IndexShorterThanItsHeader(t *testing.T) {
	commands := strictCommands(t)
	commands["header edit"] = FixCommand{Op: FixOpHeaderEdit, Field: "flags", Value: "0"}
	for name, cmd := range commands {
		t.Run(name, func(t *testing.T) {
			_, subject := fixSubject(t, strictPaths...)
			if err := os.Truncate(subject, 96); err != nil {
				t.Fatal(err)
			}
			before := readBytes(t, subject)
			if _, err := runFixCommands(subject, "", cmd); err == nil || !strings.Contains(err.Error(), "too small") {
				t.Errorf("error = %v", err)
			}
			if !slices.Equal(readBytes(t, subject), before) {
				t.Error("the index changed")
			}
		})
	}
}

// TC-9: the count in a damaged header does not decide how much is allocated.
func TestAppend_LargestCount(t *testing.T) {
	_, subject := fixSubject(t, strictPaths...)
	setEntryCount(t, subject, 1<<32-1)
	run := func(req FixRequest) (allocated uint64, err error) {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		_, err = runFixRequest(subject, "", req)
		runtime.ReadMemStats(&after)
		return after.TotalAlloc - before.TotalAlloc, err
	}
	cmd := appendCommand(t, "z.txt")
	strict, err := run(strictRequest(cmd))
	if err == nil {
		t.Error("strict: expected an error")
	}
	plain, err := run(fixRequest(cmd))
	if err != nil {
		t.Error(err)
	}
	if limit := uint64(16 << 20); strict > limit || plain > limit {
		t.Errorf("allocated %d and %d bytes", strict, plain)
	}
	if got := entriesOf(t, subject); len(got) != 5 {
		t.Errorf("%d entries, want 5", len(got))
	}
}

// TC-10.
func TestFix_BackupFolderOutsideRoot(t *testing.T) {
	commands := strictCommands(t)
	commands["header edit"] = FixCommand{Op: FixOpHeaderEdit, Field: "flags", Value: "0"}
	for name, cmd := range commands {
		t.Run(name, func(t *testing.T) {
			metaDir, subject := fixSubject(t, strictPaths...)
			outside := t.TempDir()
			if err := os.Symlink(outside, filepath.Join(metaDir, "fixes")); err != nil {
				t.Fatal(err)
			}
			before, outsideBefore := folderState(t, metaDir), folderState(t, outside)
			for _, dryRun := range []bool{false, true} {
				if dryRun && cmd.Op == FixOpHeaderEdit {
					continue
				}
				req := strictRequest(cmd)
				req.DryRun = dryRun
				if _, err := runFixRequest(subject, metaDir, req); err == nil {
					t.Errorf("dry run %t: expected an error", dryRun)
				}
			}
			plain := fixRequest(cmd)
			plain.DryRun = true
			if _, err := runFixRequest(subject, metaDir, plain); err != nil {
				t.Errorf("dry run without the option: %v", err)
			}
			assertFolder(t, metaDir, before)
			assertFolder(t, outside, outsideBefore)
		})
	}
}
