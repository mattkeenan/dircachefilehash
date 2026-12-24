package dircachefilehash

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// isPathContained checks if targetPath is contained within containerPath.
// Used by symlink-policy checks to decide whether a target is internal
// to the repository root.
func (ms *MetaStore) isPathContained(targetPath, containerPath string) bool {
	targetPath = filepath.Clean(targetPath)
	containerPath = filepath.Clean(containerPath)

	if !filepath.IsAbs(targetPath) {
		var err error
		targetPath, err = filepath.Abs(targetPath)
		if err != nil {
			return false
		}
	}

	if !filepath.IsAbs(containerPath) {
		var err error
		containerPath, err = filepath.Abs(containerPath)
		if err != nil {
			return false
		}
	}

	if targetPath == containerPath {
		return true
	}

	containerWithSep := containerPath + string(filepath.Separator)
	return strings.HasPrefix(targetPath, containerWithSep)
}

// parseSymlinkMode parses the --symlinks mode string into base mode and
// strict flag. Accepts "none|all|internal|external" optionally suffixed
// with ",strict". The legacy "contained" alias is mapped to "internal".
func parseSymlinkMode(mode string) (baseMode string, strict bool) {
	parts := strings.Split(mode, ",")
	if len(parts) == 0 {
		return "none", false
	}

	baseMode = strings.TrimSpace(parts[0])
	for i := 1; i < len(parts); i++ {
		if strings.TrimSpace(parts[i]) == "strict" {
			strict = true
		}
	}

	if baseMode == "contained" {
		baseMode = "internal"
	}

	return baseMode, strict
}

// checkSymlinkChain walks a symlink chain and reports whether all hops
// are internal (target inside RootDir) or all external. In non-strict
// mode only the final target is checked. Every step is resolved as the kernel
// does it, and compared with the resolved root.
func (ms *MetaStore) checkSymlinkChain(symlinkPath string, strict bool) (allInternal, allExternal bool, err error) {
	root, err := filepath.EvalSymlinks(ms.RootDir)
	if err != nil {
		return false, false, err
	}
	if !strict {
		finalTarget, err := filepath.EvalSymlinks(symlinkPath)
		if err != nil {
			return false, false, err
		}
		isInternal := ms.isPathContained(finalTarget, root)
		return isInternal, !isInternal, nil
	}

	currentPath, err := whereIs(symlinkPath)
	if err != nil {
		return false, false, err
	}
	allInternal, allExternal = true, true
	visited := make(map[string]bool)
	for !visited[currentPath] {
		visited[currentPath] = true

		info, err := os.Lstat(currentPath)
		if err != nil {
			return false, false, err
		}
		if info.Mode()&os.ModeSymlink == 0 {
			return allInternal, allExternal, nil
		}
		target, err := os.Readlink(currentPath)
		if err != nil {
			return false, false, err
		}
		if !filepath.IsAbs(target) {
			target = filepath.Dir(currentPath) + "/" + target
		}
		if currentPath, err = whereIs(target); err != nil {
			return false, false, err
		}
		if ms.isPathContained(currentPath, root) {
			allExternal = false
		} else {
			allInternal = false
		}
		if !allInternal && !allExternal {
			return false, false, nil
		}
	}
	return false, false, fmt.Errorf("symlink loop detected at %s", currentPath)
}

// whereIs returns path with everything resolved but its last element, as the
// kernel would. filepath.Dir and Join must not see path before that: they
// remove "s/.." as text, but s can be a symlink.
func whereIs(path string) (string, error) {
	dir, name := filepath.Split(strings.TrimRight(path, "/"))
	if name == "" || name == "." || name == ".." {
		return filepath.EvalSymlinks(path)
	}
	dir, err := filepath.EvalSymlinks(dir)
	return filepath.Join(dir, name), err
}

// shouldFollowSymlink applies the configured --symlinks mode to a single
// symlink path. Used by shouldIndex to decide whether files reached via
// a parent symlink are still in scope.
func (ms *MetaStore) shouldFollowSymlink(sr *ScanRun, symlinkPath string) bool {
	baseMode, strict := parseSymlinkMode(sr.SymlinkMode)

	if IsDebugEnabled("scan") {
		VerboseLog(3, "shouldFollowSymlink: path=%s, mode=%s (base=%s, strict=%v)", symlinkPath, sr.SymlinkMode, baseMode, strict)
	}

	switch baseMode {
	case "none":
		return false
	case "all":
		return true
	case "internal":
		allInternal, _, err := ms.checkSymlinkChain(symlinkPath, strict)
		return err == nil && allInternal
	case "external":
		_, allExternal, err := ms.checkSymlinkChain(symlinkPath, strict)
		return err == nil && allExternal
	default:
		return true
	}
}

// resolveSymlinkForScan applies the symlink-mode policy to a symlink
// entry. For directory symlinks it returns the target's FileInfo so
// the scanner recurses in; for file symlinks it returns the original
// lstat info unchanged. Returns skip=true for symlinks that should be
// dropped (broken target, policy rejection, etc.), and an error if the
// target or the way to it cannot be looked at.
func (ms *MetaStore) resolveSymlinkForScan(sr *ScanRun, currentPath string, info os.FileInfo) (_ os.FileInfo, skip bool, err error) {
	targetInfo, err := os.Stat(currentPath)
	if err != nil {
		if isGone(err) {
			return nil, true, nil
		}
		return nil, false, err
	}
	if !targetInfo.IsDir() {
		return info, false, nil
	}
	follow, err := ms.shouldFollowDirSymlink(sr, currentPath)
	return targetInfo, !follow, err
}

// shouldFollowDirSymlink applies the symlink-mode policy (none /
// internal / external / all) to a directory symlink. Debug logs
// describe every decision.
func (ms *MetaStore) shouldFollowDirSymlink(sr *ScanRun, currentPath string) (bool, error) {
	baseMode, strict := parseSymlinkMode(sr.SymlinkMode)
	switch baseMode {
	case "none":
		if IsDebugEnabled("symlinks") {
			fmt.Fprintf(os.Stderr, "[SYMLINK] Skipping directory symlink (mode=none): %s\n", currentPath)
		}
		return false, nil
	case "internal":
		return ms.checkDirSymlinkChain(currentPath, strict, true)
	case "external":
		return ms.checkDirSymlinkChain(currentPath, strict, false)
	case "all":
		if IsDebugEnabled("symlinks") {
			finalTarget, _ := filepath.EvalSymlinks(currentPath)
			fmt.Fprintf(os.Stderr, "[SYMLINK] Following directory symlink (mode=all): %s -> %s\n", currentPath, finalTarget)
		}
		return true, nil
	default:
		if IsDebugEnabled("symlinks") {
			fmt.Fprintf(os.Stderr, "[SYMLINK] Unknown mode '%s', defaulting to 'all'\n", baseMode)
		}
		return true, nil
	}
}

// checkDirSymlinkChain drives the internal/external symlink-chain
// check. internal=true requires all links in the chain to point
// inside ms.RootDir; internal=false requires all external.
func (ms *MetaStore) checkDirSymlinkChain(currentPath string, strict, internal bool) (bool, error) {
	allInternal, allExternal, err := ms.checkSymlinkChain(currentPath, strict)
	if err != nil {
		if IsDebugEnabled("symlinks") {
			fmt.Fprintf(os.Stderr, "[SYMLINK] Error checking symlink chain: %s - %v\n", currentPath, err)
		}
		return false, err
	}
	ok := allInternal
	label := "internal"
	if !internal {
		ok = allExternal
		label = "external"
	}
	if !ok {
		if IsDebugEnabled("symlinks") {
			finalTarget, _ := filepath.EvalSymlinks(currentPath)
			fmt.Fprintf(os.Stderr, "[SYMLINK] Skipping directory symlink (not %s): %s -> %s (root: %s, strict: %v)\n",
				label, currentPath, finalTarget, ms.RootDir, strict)
		}
		return false, nil
	}
	if IsDebugEnabled("symlinks") {
		finalTarget, _ := filepath.EvalSymlinks(currentPath)
		fmt.Fprintf(os.Stderr, "[SYMLINK] Following %s directory symlink: %s -> %s (root: %s, strict: %v)\n",
			label, currentPath, finalTarget, ms.RootDir, strict)
	}
	return true, nil
}
