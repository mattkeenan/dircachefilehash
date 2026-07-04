package main

import (
	"strings"
	"testing"
)

// TestFormatFileSize_UsesLowercaseKilo pins the SI-correct `kB` label for
// the CLI formatter (the fs-dedupe / status summary path) and the k->M
// unit boundary.
func TestFormatFileSize_UsesLowercaseKilo(t *testing.T) {
	cases := []struct {
		bytes int64
		want  string
	}{
		{9400, "kB"},
		{1024, "kB"},
		{1048576, "MB"},
	}
	for _, tc := range cases {
		got := formatFileSize(tc.bytes)
		if !strings.Contains(got, tc.want) {
			t.Errorf("formatFileSize(%d) = %q, want unit %q", tc.bytes, got, tc.want)
		}
		if strings.Contains(got, "KB") {
			t.Errorf("formatFileSize(%d) = %q, must not contain uppercase KB", tc.bytes, got)
		}
	}
}
