package dircachefilehash

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// backupFixture writes .dcfh/main.idx (mode 0640) with "backed-up", backs
// it up, then rewrites it to "current".
func backupFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".dcfh"), 0o700); err != nil {
		t.Fatal(err)
	}
	idx := filepath.Join(dir, ".dcfh", "main.idx")
	if err := os.WriteFile(idx, []byte("backed-up"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(idx, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := CreateBackup(idx, "test", "fixture", true, 0, true, nil); err != nil {
		t.Fatalf("backup: %v", err)
	}
	if err := os.WriteFile(idx, []byte("current"), 0o640); err != nil {
		t.Fatal(err)
	}
	return idx
}

func inode(t *testing.T, path string) uint64 {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Sys().(*syscall.Stat_t).Ino
}

// TC-15: PopBackup replaces the index by rename, never in place, so a
// loaded mapping that drops and refaults pages keeps reading the old file.
func TestPopBackupRestoresByRename(t *testing.T) {
	idx := backupFixture(t)
	before := inode(t, idx)

	if _, err := PopBackup(idx); err != nil {
		t.Fatalf("pop: %v", err)
	}
	if got, _ := os.ReadFile(idx); string(got) != "backed-up" { //nolint:gosec // G304: test fixture path
		t.Errorf("content %q, want backup", got)
	}
	if inode(t, idx) == before {
		t.Error("index rewritten in place (same inode)")
	}
	if info, _ := os.Stat(idx); info.Mode().Perm() != 0o640 {
		t.Errorf("mode %v, want 0640", info.Mode().Perm())
	}
	if _, err := os.Stat(idx + ".restore.tmp"); !os.IsNotExist(err) {
		t.Errorf("restore temp left behind: %v", err)
	}
}

// A planted .restore.tmp symlink is neither written through nor chmodded.
func TestPopBackupIgnoresPlantedTempSymlink(t *testing.T) {
	idx := backupFixture(t)
	victim := filepath.Join(t.TempDir(), "victim")
	if err := os.WriteFile(victim, []byte("victim"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, idx+".restore.tmp"); err != nil {
		t.Fatal(err)
	}

	if _, err := PopBackup(idx); err != nil {
		t.Fatalf("pop: %v", err)
	}
	info, err := os.Lstat(idx)
	if err != nil || !info.Mode().IsRegular() {
		t.Fatalf("index not a regular file: %v %v", info, err)
	}
	if got, _ := os.ReadFile(victim); string(got) != "victim" { //nolint:gosec // G304: test fixture path
		t.Errorf("victim written through symlink: %q", got)
	}
	if vi, _ := os.Stat(victim); vi.Mode().Perm() != 0o600 {
		t.Errorf("victim mode changed to %v", vi.Mode().Perm())
	}
}

// Metadata naming a file outside the backup dir is skipped, so the file is
// neither restored from nor deleted.
func TestPopBackupRefusesBackupOutsideStack(t *testing.T) {
	idx := backupFixture(t)
	backups, err := ListBackups(idx)
	if err != nil || len(backups) != 1 {
		t.Fatalf("list: %v %v", backups, err)
	}
	victim := filepath.Join(t.TempDir(), "victim.idx")
	if err := os.WriteFile(victim, []byte("victim"), 0o600); err != nil {
		t.Fatal(err)
	}
	meta := backups[0]
	metaPath := strings.TrimSuffix(meta.BackupFile, ".idx") + ".json"
	meta.BackupFile = victim
	if err := saveBackupMetadata(meta, metaPath); err != nil {
		t.Fatal(err)
	}

	if _, err := PopBackup(idx); err == nil {
		t.Fatal("pop succeeded from a backup outside the stack")
	}
	if got, _ := os.ReadFile(idx); string(got) != "current" { //nolint:gosec // G304: test fixture path
		t.Errorf("content %q, want unchanged", got)
	}
	if _, err := DiscardBackup(idx); err == nil {
		t.Error("discard succeeded on a backup outside the stack")
	}
	if _, err := os.Stat(victim); err != nil {
		t.Errorf("victim removed: %v", err)
	}
}

// TC-16: a failed rename leaves the index untouched and removes the temp.
func TestPopBackupRenameFault(t *testing.T) {
	idx := backupFixture(t)
	errFault := errors.New("injected")
	withRenameFault(t, errFault)

	if _, err := PopBackup(idx); !errors.Is(err, errFault) {
		t.Fatalf("err %v, want injected fault", err)
	}
	if got, _ := os.ReadFile(idx); string(got) != "current" { //nolint:gosec // G304: test fixture path
		t.Errorf("content %q, want unchanged", got)
	}
	if _, err := os.Stat(idx + ".restore.tmp"); !os.IsNotExist(err) {
		t.Errorf("restore temp left behind: %v", err)
	}
}
