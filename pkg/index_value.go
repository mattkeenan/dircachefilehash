package dircachefilehash

// Index is the in-memory result of loading one .idx file: the mmap'd
// bytes (refcounted), the parsed binaryEntryRef slice that points into
// those bytes, and the stat identity used by the memo's invalidation
// check.
//
// Lifetime: an Index holds one ref on its File, owned by the read-only
// mmap memo and released via release() when Close drains it.
type Index struct {
	File *mmapIndexFile
	Refs []binaryEntryRef
	Stat cachedStat
	// Sorted is true when Refs is strictly ascending by path, so it can be
	// streamed directly instead of being built into a skiplist.
	Sorted bool
}

// release DecRefs the underlying mmap. Safe on a nil receiver and on
// an Index whose File was never set.
func (idx *Index) release() {
	if idx == nil || idx.File == nil {
		return
	}
	idx.File.DecRef()
}
