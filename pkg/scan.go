package dircachefilehash

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"syscall"
)

// scanPath walks the repository in path order and sends the files as they are
// found. paths are clean and relative to the root, and limit the walk to what
// lies inside them and the directories that lead there; empty means everything.
func (ms *MetaStore) scanPath(ctx context.Context, sr *ScanRun, paths []string, resultChan chan<- *scannedPath) error {
	defer VerboseEnter()()
	defer close(resultChan)

	if IsDebugEnabled("scan") {
		VerboseLog(3, "scanPath: scanning %q in %s", paths, ms.RootDir)
	}

	// Load ignore patterns if not already loaded
	if err := ms.ignoreManager.LoadIgnorePatterns(); err != nil {
		return fmt.Errorf("failed to load ignore patterns: %w", err)
	}
	return ms.scanPathRecursive(ctx, sr, paths, resultChan)
}

// enqueueNext queues what to look at in the directory currentPath: everything
// if it is inside the paths, else only what leads to them. It does not list a
// directory of the second kind: a listing can fail, and would make the paths
// look gone.
func (ms *MetaStore) enqueueNext(pathQueue []string, currentPath, relPath string, paths []string) []string {
	if insidePaths(paths, relPath) {
		return ms.enqueueDirChildren(pathQueue, currentPath)
	}
	var parts []string
	for _, p := range paths {
		rest := p
		if relPath != "." {
			var below bool
			if rest, below = strings.CutPrefix(p, relPath+"/"); !below {
				continue
			}
		}
		name, _, _ := strings.Cut(rest, "/")
		parts = append(parts, filepath.Join(currentPath, name))
	}
	slices.Sort(parts)
	return ms.insertSorted(pathQueue, slices.Compact(parts))
}

// shouldIndex determines if a file should be included in the index based on:
// - Symlink following rules (for directory symlinks in the path)
// - Ignore patterns
// Returns false if the file should be treated as deleted/not indexed
func (ms *MetaStore) shouldIndex(sr *ScanRun, relPath string) bool {
	// Check if any parent directory is an unfollowed symlink
	dir := filepath.Dir(relPath)
	for dir != "." && dir != "/" && dir != "" {
		fullPath := filepath.Join(ms.RootDir, dir)
		if info, err := os.Lstat(fullPath); err == nil && info.Mode()&os.ModeSymlink != 0 {
			// This is a symlink - check if we would follow it
			if !ms.shouldFollowSymlink(sr, fullPath) {
				if IsDebugEnabled("symlinks") {
					fmt.Fprintf(os.Stderr, "[SYMLINK] File %s under unfollowed symlink %s\n", relPath, dir)
				}
				return false
			}
		}
		dir = filepath.Dir(dir)
	}

	// Check ignore patterns if deindexing is enabled
	if ms.ignoreIsDeindex && ms.ignoreManager.ShouldIgnore(relPath) {
		if IsDebugEnabled("scan") {
			VerboseLog(3, "shouldIndex: ignoring path due to ignore pattern: %s", relPath)
		}
		return false
	}

	// Legacy callback pipeline only has the path; stat-using predicates
	// silently no-op via scanIgnoreDrops's error swallow.
	if sr.scanIgnoreDrops(relPath, nil, "shouldIndex") {
		return false
	}

	return true
}

// scanPathRecursive recursively scans the repository, limited to paths, and
// streams results as they're found.
// This provides significant performance benefits:
// 1. No memory buildup - results are streamed immediately
// 2. Hwang-Lin comparison can start before scanning is complete
// 3. Maintains sorted order by processing paths alphabetically
func (ms *MetaStore) scanPathRecursive(ctx context.Context, sr *ScanRun, paths []string, resultChan chan<- *scannedPath) error {
	// The root itself is not judged: no filter or symlink rule may skip it.
	pathQueue := ms.enqueueNext(nil, filepath.Clean(ms.RootDir), ".", paths)
	metaDir := ms.MetaDir

	for len(pathQueue) > 0 {
		if err := ctx.Err(); err != nil {
			if IsDebugEnabled("scanning") {
				fmt.Fprintf(os.Stderr, "[SCAN] Filesystem scan interrupted by shutdown\n")
			}
			return fmt.Errorf("scan interrupted: %w", err)
		}

		currentPath := pathQueue[0]
		pathQueue = pathQueue[1:]

		info, relPath, ok := ms.statAndFilter(sr, currentPath)
		if !ok {
			continue
		}

		switch {
		case info.IsDir():
			if currentPath == metaDir {
				continue
			}
			pathQueue = ms.enqueueNext(pathQueue, currentPath, relPath, paths)
		case info.Mode().IsRegular(), info.Mode()&os.ModeSymlink != 0:
			if currentPath == ms.IndexFile || currentPath == ms.CacheFile {
				continue
			}
			resultChan <- makeScannedPath(currentPath, relPath, info)
		}
	}

	return nil
}

// statAndFilter lstat's path, computes the relative path, and applies
// the ignore-manager filter, the symlink policy and --ignore. Returns
// (info, relPath, true) to process, with the target's info for a followed
// directory symlink, or a zero (nil, "", false) to skip entirely.
func (ms *MetaStore) statAndFilter(sr *ScanRun, currentPath string) (os.FileInfo, string, bool) {
	info, err := os.Lstat(currentPath)
	if err != nil {
		return nil, "", false
	}
	relPath, err := filepath.Rel(ms.RootDir, currentPath)
	if err != nil {
		return nil, "", false
	}
	if ms.ignoreManager.ShouldIgnore(relPath) {
		return nil, "", false
	}
	if info.Mode()&os.ModeSymlink != 0 {
		var skip bool
		if info, skip = ms.resolveSymlinkForScan(sr, currentPath, info); skip {
			return nil, "", false
		}
	}
	// The size or age of a directory says nothing about the files in it, so
	// --ignore judges a directory, or a link to one, by its name and path only.
	filterInfo := info
	if info.IsDir() {
		filterInfo = nil
	}
	if sr.scanIgnoreDrops(relPath, filterInfo, "statAndFilter") {
		return nil, "", false
	}
	return info, relPath, true
}

// scanFilterEntry adapts (relPath, optional os.FileInfo) into a
// FilterEntry. Hash and stat accessors return errScanFilterUnavailable
// when their data isn't reachable; scanIgnoreDrops swallows the error
// so an --ignore --hash X predicate is a scan-time no-op rather than
// a false drop.
type scanFilterEntry struct {
	relPath string
	info    os.FileInfo
}

var errScanFilterUnavailable = errors.New("scan filter: predicate data not available at scan-time")

func (e *scanFilterEntry) RelativePath() (string, error) { return e.relPath, nil }
func (e *scanFilterEntry) IsDeleted() (bool, error)      { return false, nil }
func (e *scanFilterEntry) HashType() (uint16, error)     { return 0, errScanFilterUnavailable }
func (e *scanFilterEntry) HashString() (string, error)   { return "", errScanFilterUnavailable }

func (e *scanFilterEntry) FileSize() (int64, error) {
	if e.info == nil {
		return 0, errScanFilterUnavailable
	}
	return e.info.Size(), nil
}

func (e *scanFilterEntry) Mode() (uint32, error) {
	if e.info == nil {
		return 0, errScanFilterUnavailable
	}
	return uint32(e.info.Mode()), nil
}

func (e *scanFilterEntry) MTimeWall() (uint64, error) {
	if e.info == nil {
		return 0, errScanFilterUnavailable
	}
	return timeWall(e.info.ModTime()), nil
}

func (e *scanFilterEntry) UID() (uint32, error) {
	sys, ok := e.statSys()
	if !ok {
		return 0, errScanFilterUnavailable
	}
	return sys.Uid, nil
}

func (e *scanFilterEntry) GID() (uint32, error) {
	sys, ok := e.statSys()
	if !ok {
		return 0, errScanFilterUnavailable
	}
	return sys.Gid, nil
}

func (e *scanFilterEntry) Dev() (uint64, error) {
	sys, ok := e.statSys()
	if !ok {
		return 0, errScanFilterUnavailable
	}
	return sys.Dev, nil
}

func (e *scanFilterEntry) CTimeWall() (uint64, error) {
	sys, ok := e.statSys()
	if !ok {
		return 0, errScanFilterUnavailable
	}
	return encodeWallTime(sys.Ctim.Sec, sys.Ctim.Nsec), nil
}

func (e *scanFilterEntry) statSys() (*syscall.Stat_t, bool) {
	if e.info == nil {
		return nil, false
	}
	sys, ok := e.info.Sys().(*syscall.Stat_t)
	if !ok || sys == nil {
		return nil, false
	}
	return sys, true
}

// enqueueDirChildren reads the given directory's entries, sorts them,
// and merges the new paths into the sorted pathQueue.
func (ms *MetaStore) enqueueDirChildren(pathQueue []string, currentPath string) []string {
	entries, err := os.ReadDir(currentPath)
	if err != nil {
		return pathQueue
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	newPaths := make([]string, 0, len(entries))
	for _, entry := range entries {
		newPaths = append(newPaths, filepath.Join(currentPath, entry.Name()))
	}
	return ms.insertSorted(pathQueue, newPaths)
}

// makeScannedPath builds the *scannedPath sent downstream. Debug
// logging lives here so both the regular-file and file-symlink
// branches emit consistent breadcrumbs.
func makeScannedPath(currentPath, relPath string, info os.FileInfo) *scannedPath {
	stat := info.Sys().(*syscall.Stat_t)
	kind := "file"
	if info.Mode()&os.ModeSymlink != 0 {
		kind = "symlink"
	}
	if IsDebugEnabled("scanning") {
		fmt.Fprintf(os.Stderr, "[SCAN] Scanned %s: %s\n", kind, relPath)
	}
	if IsDebugEnabled("scan") {
		VerboseLog(3, "scanPathRecursive: found %s %s", kind, relPath)
	}
	return &scannedPath{
		AbsPath:  currentPath,
		RelPath:  relPath,
		Info:     info,
		StatInfo: stat,
	}
}

// insertSorted inserts new paths into an existing sorted slice maintaining order
func (ms *MetaStore) insertSorted(existing []string, newPaths []string) []string {
	if len(newPaths) == 0 {
		return existing
	}
	if len(existing) == 0 {
		// Just sort and return new paths
		sort.Strings(newPaths)
		return newPaths
	}

	// Merge the two sorted slices
	result := make([]string, 0, len(existing)+len(newPaths))

	// Sort new paths first
	sort.Strings(newPaths)

	i, j := 0, 0
	for i < len(existing) && j < len(newPaths) {
		if existing[i] <= newPaths[j] {
			result = append(result, existing[i])
			i++
		} else {
			result = append(result, newPaths[j])
			j++
		}
	}

	// Append remaining elements
	for i < len(existing) {
		result = append(result, existing[i])
		i++
	}
	for j < len(newPaths) {
		result = append(result, newPaths[j])
		j++
	}

	return result
}
