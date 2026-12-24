//go:build linux

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The TC numbers are those of task 44.

// TC-2, TC-14, TC-16: what the commands say about twelve files that cannot be
// read. One has a name that would change the colour of the terminal.
func TestUnhashedFilesInOutput(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read every file")
	}
	bin, repo := newCLIRepo(t)
	runSplit(t, bin, repo, "update")
	runSplit(t, bin, repo, "snapshot", "create", "--tag", "t")
	names := []string{"f00\x1b[31m"}
	for i := 1; i < 12; i++ {
		names = append(names, fmt.Sprintf("f%02d", i))
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(name), 0); err != nil {
			t.Fatal(err)
		}
	}
	wantUnreadOutput(t, bin, repo, names, "f0")
}

// TC-16.
func TestErrorText(t *testing.T) {
	for in, want := range map[string]string{
		"plain":                         "plain",
		"":                              "",
		"a\x1b[31m\nb\x07":              `a\x1b[31m` + "\n" + `b\a`,
		"unknown\n\nDid you?\n\tstat\n": "unknown\n\nDid you?\n\tstat\n",
	} {
		if got := errorText(errors.New(in)); got != want {
			t.Errorf("%q gives %q, want %q", in, got, want)
		}
	}
	bin, repo := newCLIRepo(t)
	var out, errOut bytes.Buffer
	if err := runDcfhTo(t, &out, &errOut, bin, repo, "statsu"); err == nil {
		t.Error("dcfh statsu succeeded")
	}
	if !strings.Contains(errOut.String(), "Did you mean this?\n\tstatus\n") {
		t.Errorf("stderr %q", errOut.String())
	}
	errOut.Reset()
	if err := runDcfhTo(t, &out, &errOut, bin, repo, "x\x1b[31m"); err == nil || strings.Contains(errOut.String(), "\x1b") {
		t.Errorf("error %v, stderr %q", err, errOut.String())
	}
}
