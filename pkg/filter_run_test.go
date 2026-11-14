package dircachefilehash

import (
	"strings"
	"testing"
)

func TestParseIndexRef_FilesystemAlias(t *testing.T) {
	for _, sel := range []string{"fs-scan", "filesystem"} {
		ref, err := ParseIndexRef("/meta", sel)
		if err != nil {
			t.Fatalf("%s: %v", sel, err)
		}
		if ref != (IndexRef{Type: RefTypeFsScan}) {
			t.Errorf("%s resolved to %+v, want fs-scan", sel, ref)
		}
	}
}

func TestCanonicalName(t *testing.T) {
	cases := map[string]string{
		"filesystem":       "fs-scan",
		"fs-scan":          "fs-scan",
		"main":             "main",
		"cache+main":       "cache+main",
		"snapshot:monthly": "snapshot:monthly", // tags are not resolved
		"./a/../b.idx":     "./a/../b.idx",     // paths are not cleaned
		"../x..y.idx":      "../x..y.idx",
	}
	for in, want := range cases {
		if got := CanonicalName(in); got != want {
			t.Errorf("CanonicalName(%q) = %q, want %q", in, got, want)
		}
	}
}

// A virtual selector has no file to iterate; dropping it silently would make
// `dcfhfind main filesystem` search only main and exit 0.
func TestResolveIndexSelectors_RejectsVirtual(t *testing.T) {
	meta := t.TempDir()
	for _, sel := range []string{"filesystem", "fs-scan", "cache+main", "snapshot:x"} {
		_, err := ResolveIndexSelectors(meta, []string{"main", sel})
		if err == nil {
			t.Errorf("%s: expected error, got nil", sel)
			continue
		}
		if !strings.Contains(err.Error(), `"`+sel+`"`) {
			t.Errorf("%s: error does not name the selector: %v", sel, err)
		}
	}
}
