package dircachefilehash

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
)

// unreadPlaces holds the paths that a scan could not look at, and the files whose
// content could not be read. The walk and the hash workers add while the
// comparison asks.
type unreadPlaces struct {
	mu    sync.Mutex
	seen  map[string]bool // place -> the place itself was seen, only what is below was not
	files map[string]bool // stands for the path itself, never for what was below it
}

// What add can say about the place itself.
const (
	placeSeen    = true
	placeNotSeen = false
)

// add notes that the scan could not look at place, or with placeSeen only not
// at what is below it. The root is never a place: nothing would be left to
// compare, so it is an error.
func (u *unreadPlaces) add(place string, seen bool) error {
	if place == "." {
		return errors.New("cannot read the root of the repository")
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.seen == nil {
		u.seen = make(map[string]bool)
	}
	u.seen[place] = u.seen[place] || seen
	return nil
}

// addFile notes that the content of the file at path could not be read.
func (u *unreadPlaces) addFile(path string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.files == nil {
		u.files = make(map[string]bool)
	}
	u.files[path] = true
}

// isUnhashed reports whether path was given to addFile.
func (u *unreadPlaces) isUnhashed(path string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.files[path]
}

// covers reports whether the scan could not tell if path exists, or what is in
// it. A nil list covers nothing.
func (u *unreadPlaces) covers(path string) bool {
	if u == nil {
		return false
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.files[path] {
		return true
	}
	if len(u.seen) == 0 {
		return false
	}
	if seen, ok := u.seen[path]; ok && !seen {
		return true
	}
	// A damaged index can hold an absolute path, which never gets to ".".
	for dir := filepath.Dir(path); dir != "." && dir != "/"; dir = filepath.Dir(dir) {
		if _, ok := u.seen[dir]; ok {
			return true
		}
	}
	return false
}

// places returns the paths of both kinds in order, each once.
func (u *unreadPlaces) places() []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	all := slices.AppendSeq(slices.Collect(maps.Keys(u.seen)), maps.Keys(u.files))
	slices.Sort(all)
	return slices.Compact(all)
}

// lstatFailed judges a failed look at abs, which is rel below the root.
func (u *unreadPlaces) lstatFailed(abs, rel string, err error) error {
	if isGone(err) || u.covers(rel) {
		return nil
	}
	// EACCES can come from the path itself, as with another user's FUSE mount.
	// Only a directory that may not be entered refuses its own "/.", which
	// filepath.Join would remove.
	if errors.Is(err, syscall.EACCES) {
		if _, dirErr := os.Lstat(filepath.Dir(abs) + "/."); errors.Is(dirErr, syscall.EACCES) {
			return u.add(filepath.Dir(rel), placeSeen)
		}
	}
	return u.add(rel, placeNotSeen)
}

// listingFailed judges the error that ended the listing of the directory rel.
// The names that came before it still count as seen.
func (u *unreadPlaces) listingFailed(root, rel string, err error) error {
	switch {
	case rel == ".":
		return rootError(root, err)
	case isGone(err):
		return nil
	}
	return u.add(rel, placeSeen)
}

// isGone reports whether a failed look showed that nothing is there. Any other
// error leaves that open.
func isGone(err error) bool {
	return errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.ENOTDIR) || errors.Is(err, syscall.ELOOP)
}

// checkRoot fails unless root is a directory that may be entered. A symlink to
// one will do.
func checkRoot(root string) error {
	if _, err := os.Stat(root + "/."); err != nil {
		return rootError(root, err)
	}
	return nil
}

func rootError(root string, err error) error {
	return fmt.Errorf("cannot read the root of the repository %q: %w", root, withoutPath(err))
}

// withoutPath gives the reason in a PathError, which has the path unquoted. All
// that is wrapped around it is lost.
func withoutPath(err error) error {
	if pe, ok := errors.AsType[*os.PathError](err); ok {
		return pe.Err
	}
	return err
}
