package dircachefilehash

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// FileStatus represents the status of a file
type FileStatus int

const (
	StatusUnchanged FileStatus = iota
	StatusModified
	StatusAdded
	StatusDeleted
)

// CleanStatus represents the clean status of index files
type CleanStatus struct {
	MainIndex    bool     `json:"main_index"`
	CacheIndex   bool     `json:"cache_index"`
	TempIndices  []string `json:"temp_indices,omitempty"` // List of temporary index files found
	HasTempFiles bool     `json:"has_temp_files"`         // True if any temp files exist
}

// StatusResult represents the result of a status check
type StatusResult struct {
	Modified      []string     `json:"modified"`
	Added         []string     `json:"added"`
	Deleted       []string     `json:"deleted"`
	ModifiedBytes int64        `json:"modified_bytes"`
	AddedBytes    int64        `json:"added_bytes"`
	DeletedBytes  int64        `json:"deleted_bytes"`
	CleanStatus   *CleanStatus `json:"clean_status,omitempty"` // Only included when verbose

	// DeletedSizes maps each deleted path to its last-known size, mirroring
	// UpdateResult.DeletedSizes: the interactive tree is sourced from the
	// right ref, where a deleted path has no entry. Unlike an UpdateResult,
	// a StatusResult from Diff may outlive MetaStore.Close.
	DeletedSizes map[string]int64 `json:"deleted_sizes,omitempty"`

	// Warnings are non-fatal problems, as in UpdateResult: what the scan could
	// not read, and so left out.
	Warnings []string `json:"warnings,omitempty"`
}

// refreshFsScanCache runs the cache-refreshing scan pipeline that used to
// live inline inside the Status verb: it compares main against the
// filesystem, using the cache as the hash lookup, and writes changes to a
// fresh cache-{ts}.idx, renamed to cache.idx on success. Callers wanting
// the refreshed cache+main view open it afterwards (mainCacheIterator).
//
// On error the cache may still have been partially written (the
// timestamped file is left in place for startup merge).
func (ms *MetaStore) refreshFsScanCache(ctx context.Context, sr *ScanRun) error {
	// The cache is loaded first so a cache error leaves no iterator open.
	cacheSkiplistPre, err := ms.loadCacheIndex()
	if err != nil {
		return fmt.Errorf("failed to load cache index: %w", err)
	}
	if IsDebugEnabled("scan") {
		VerboseLog(3, "refreshFsScanCache: cacheSkiplist length = %d", cacheSkiplistPre.Length())
	}

	existingIterator, err := ms.mainIterator(ctx, "existing")
	if err != nil {
		return err
	}

	cacheTempFileName := ms.GenerateTimestampedFileName("cache")
	scanIterator := NewFilesystemScanIterator(ctx, sr, []string{}, "scan")

	scanErr := RunStatusPipeline(ctx, ms, sr, cacheSkiplistPre, existingIterator, scanIterator, cacheTempFileName)
	finaliseStatusCache(ms, cacheTempFileName, scanErr == nil)

	if scanErr != nil {
		if IsDebugEnabled("scan") {
			fmt.Fprintf(os.Stderr, "[STATUS] Pipeline error: %v\n", scanErr)
		}
		return scanErr
	}
	if IsDebugEnabled("scan") {
		fmt.Fprintf(os.Stderr, "[STATUS] Pipeline completed; cache.idx refreshed\n")
	}
	return nil
}

// finaliseStatusCache handles the success/failure branches of the
// Status cache lifecycle: rename to cache.idx and cleanup on success,
// leave the timestamped file for startup merge on failure.
func finaliseStatusCache(ms *MetaStore, cacheTempFileName string, ok bool) {
	if !ok {
		if IsDebugEnabled("scan") {
			fmt.Fprintf(os.Stderr, "[STATUS] Operation incomplete - leaving %s for startup merge\n", filepath.Base(cacheTempFileName))
		}
		return
	}
	if err := promoteCacheIndex(ms, cacheTempFileName); err != nil && IsDebugEnabled("scan") {
		fmt.Fprintf(os.Stderr, "[STATUS] Warning: %v\n", err)
	}
}

// promoteCacheIndex atomically renames a complete temp index into cache.idx,
// and removes the timestamped files that it supersedes.
func promoteCacheIndex(ms *MetaStore, tempName string) error {
	if err := fsRename(tempName, ms.CacheFile); err != nil {
		return fmt.Errorf("failed to rename %s to cache.idx: %w", tempName, err)
	}
	if cleanupErr := ms.CleanupTimestampedCacheFiles(); cleanupErr != nil && IsDebugEnabled("scan") {
		fmt.Fprintf(os.Stderr, "[CACHE] Warning: failed to cleanup timestamped cache files: %v\n", cleanupErr)
	}
	return nil
}

// collectCleanStatus gathers the verbose --v clean-status snapshot:
// whether main/cache indices load cleanly and which temp indices are
// present. Stat failures collapse to "false" rather than propagating.
func collectCleanStatus(ms *MetaStore) *CleanStatus {
	cs := &CleanStatus{}
	if _, err := os.Stat(ms.IndexFile); err == nil {
		cs.MainIndex = true
	}
	if _, err := os.Stat(ms.CacheFile); err == nil {
		cs.CacheIndex = true
	}
	if tempFiles, err := ms.scanForTempIndices(); err == nil {
		cs.TempIndices = tempFiles
		cs.HasTempFiles = len(tempFiles) > 0
	}
	return cs
}

// HasChanges returns true if there are any changes
func (sr *StatusResult) HasChanges() bool {
	return len(sr.Modified) > 0 || len(sr.Added) > 0 || len(sr.Deleted) > 0
}

// TotalChanges returns the total number of changed files
func (sr *StatusResult) TotalChanges() int {
	return len(sr.Modified) + len(sr.Added) + len(sr.Deleted)
}
