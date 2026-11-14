package main

import (
	"bytes"
	"strings"
	"testing"

	dcfh "github.com/mattkeenan/dircachefilehash/pkg"
)

// Entry paths may come from an arbitrary index file: both human renderers
// must escape control bytes (they change together or FR5 breaks).
func TestRenderersSanitiseEntryPaths(t *testing.T) {
	hostile := "evil\x1b[2J\x07.txt"
	sr := &dcfh.StatusResult{Added: []string{hostile}, Modified: []string{hostile}, Deleted: []string{hostile}}
	var a, b bytes.Buffer
	renderDiffHuman(&a, "main", "x.idx", sr)
	renderStatusHuman(&b, "/r", "", "", sr, 1)
	for name, out := range map[string]string{"diff": a.String(), "status": b.String()} {
		if strings.ContainsAny(out, "\x1b\x07") {
			t.Errorf("%s renderer emitted raw control bytes: %q", name, out)
		}
	}
}

// The tail-segment root-flag rejection lives in the shared parser, so it
// covers every scope-marker command.
func TestTailRootFlagRejectedForAllScopeCommands(t *testing.T) {
	for _, c := range []string{cmdStatus, cmdUpdate, cmdDupes, cmdDiff} {
		_, _, _, _, _, err := resolveScopes([]string{"--ignore", "--name", "x", "--meta-dir=/elsewhere"}, c)
		if err == nil || !strings.Contains(err.Error(), "must precede the first --print/--ignore marker") {
			t.Errorf("%s: err=%v, want tail --meta-dir rejected", c, err)
		}
	}
}
