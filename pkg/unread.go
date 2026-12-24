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

// unreadPlaces holds the paths that a scan could not look at. The walk adds
// while the comparison asks.
type unreadPlaces struct {
	mu   sync.Mutex
	seen map[string]bool // place -> the place itself was seen, only what is below was not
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

// covers reports whether the scan could not tell if path exists. A nil list
// covers nothing.
func (u *unreadPlaces) covers(path string) bool {
	if u == nil {
		return false
	}
	u.mu.Lock()
	defer u.mu.Unlock()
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

// places returns the paths in order.
func (u *unreadPlaces) places() []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return slices.Sorted(maps.Keys(u.seen))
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

// rootError leaves the path out of err, which has it unquoted.
func rootError(root string, err error) error {
	if pe := (*os.PathError)(nil); errors.As(err, &pe) {
		err = pe.Err
	}
	return fmt.Errorf("cannot read the root of the repository %q: %w", root, err)
}
