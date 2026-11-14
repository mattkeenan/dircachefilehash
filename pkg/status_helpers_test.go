package dircachefilehash

import (
	"context"
	"strconv"
)

// runStatus compares main.idx against the current filesystem, writing
// changes to cache.idx, and returns a structured StatusResult describing
// the diff. It is a thin wrapper over Diff(main, fs-scan); the cache
// write is the side-effect of opening fs-scan. The --v clean-status
// snapshot remains a Status-only feature, attached to the result here.
//
// filter, when non-nil, narrows the reported result without affecting
// the cache write — the cache always reflects on-disk truth so a future
// status without the filter sees the same state.
//
// Test-only since task 32: production status routes through DiffRefs.
func runStatus(ctx context.Context, ms *MetaStore, sr *ScanRun, flags map[string]string, filter FilterExpr) (*StatusResult, error) { //nolint:unparam // moved verbatim from production so the 28 callsites compile untouched
	defer VerboseEnter()()

	ms.applyOverridesToScanRun(sr, flags)

	result, err := Diff(ctx, ms, sr, IndexRef{Type: RefTypeMain}, IndexRef{Type: RefTypeFsScan}, filter)
	if err != nil {
		return result, err
	}

	if verbose, exists := flags["v"]; exists && verbose != "" {
		if level, atoiErr := strconv.Atoi(verbose); atoiErr == nil && level > 0 {
			result.CleanStatus = collectCleanStatus(ms)
		}
	}

	return result, nil
}
