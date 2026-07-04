package dircachefilehash

import (
	"strings"
	"testing"
)

// TestFormatHumanSize_UsesLowercaseKilo pins the SI-correct `kB` label and
// the k->M unit boundary. FormatHumanSize derives the unit via bits.Len64,
// so the boundary probes guard against a unitIndex off-by-one silently
// reintroducing a wrong prefix.
func TestFormatHumanSize_UsesLowercaseKilo(t *testing.T) {
	cases := []struct {
		bytes int64
		want  string
	}{
		{9400, "kB"},
		{1024, "kB"},
		{1048576, "MB"},
	}
	for _, tc := range cases {
		got := FormatHumanSize(tc.bytes)
		if !strings.Contains(got, tc.want) {
			t.Errorf("FormatHumanSize(%d) = %q, want unit %q", tc.bytes, got, tc.want)
		}
		if strings.Contains(got, "KB") {
			t.Errorf("FormatHumanSize(%d) = %q, must not contain uppercase KB", tc.bytes, got)
		}
	}
}

// TestParseHumanSize_KilobyteSpellingsDecoupled asserts the parse path
// accepts both the old (KB) and new (kB) spellings. ParseHumanSize
// upper-cases its input (human_size.go), so it is independent of the
// format-side relabel: this test is expected to pass before the fix too,
// and exists to pin that the two paths stay decoupled.
func TestParseHumanSize_KilobyteSpellingsDecoupled(t *testing.T) {
	for _, in := range []string{"1kB", "1KB", "1k", "1K"} {
		got, err := ParseHumanSize(in)
		if err != nil {
			t.Fatalf("ParseHumanSize(%q) unexpected error: %v", in, err)
		}
		if got != 1024 {
			t.Errorf("ParseHumanSize(%q) = %d, want 1024", in, got)
		}
	}
}
