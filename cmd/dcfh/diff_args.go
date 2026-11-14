package main

import (
	"fmt"
	"strings"
)

// parseRefArgs turns diff's positional arguments into a (left, right) pair.
// It is pure and total: no I/O, every input either parses or errors.
//
//   - zero args: (main, fs-scan), so bare `dcfh diff` ≡ `dcfh status`
//   - two args: taken verbatim, never split, even when one contains `..`
//   - one arg: a keyword-only range — no `/`, exactly one `..`, both sides
//     non-empty
//
// Argv-only invariant: refs that fall through to RefTypeFile get no
// confinement on the read path, so never call this with refs sourced from
// config, a request struct or the wire.
func parseRefArgs(args []string) (left, right string, err error) {
	switch len(args) {
	case 0:
		return "main", "fs-scan", nil
	case 1:
		return parseRange(args[0])
	case 2:
		return args[0], args[1], nil
	default:
		return "", "", fmt.Errorf("diff takes at most two refs, got %d: %q", len(args), args)
	}
}

func parseRange(arg string) (left, right string, err error) {
	if strings.Contains(arg, "/") {
		return "", "", fmt.Errorf("range %q contains '/': ranges take keyword refs only; use the two-argument form (dcfh diff <left> <right>)", arg)
	}
	switch strings.Count(arg, "..") {
	case 0:
		return "", "", fmt.Errorf("diff needs two refs: got %q (use <left>..<right> or two arguments)", arg)
	case 1:
	default:
		return "", "", fmt.Errorf("range %q is ambiguous: it must contain exactly one '..'", arg)
	}
	left, right, _ = strings.Cut(arg, "..")
	if left == "" || right == "" {
		return "", "", fmt.Errorf("range %q needs a ref on both sides of '..'", arg)
	}
	return left, right, nil
}
