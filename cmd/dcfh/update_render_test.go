package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	dcfh "github.com/mattkeenan/dircachefilehash/pkg"
)

func TestRenderUpdateResult(t *testing.T) {
	const warning = "main.idx not replaced; new index retained at /r/.dcfh/main-1.idx: injected\x1b[31m"
	clean := &dcfh.UpdateResult{FileCount: 3, TotalSize: 21}
	warned := &dcfh.UpdateResult{FileCount: 3, TotalSize: 21, Warnings: []string{warning}}

	render := func(format OutputFormat, res *dcfh.UpdateResult) (string, string, bool) {
		var stdout, stderr bytes.Buffer
		show := renderUpdateResult(&stdout, &stderr, format, "/r", nil, res, 1500*time.Millisecond)
		return stdout.String(), stderr.String(), show
	}

	t.Run("human/clean", func(t *testing.T) {
		out, errOut, show := render(OutputHuman, clean)
		if out != "Updated index\n" || errOut != "" || !show {
			t.Errorf("got stdout %q stderr %q showTree %v", out, errOut, show)
		}
	})
	t.Run("human/warning", func(t *testing.T) {
		out, errOut, show := render(OutputHuman, warned)
		want := "Warning: " + dcfh.SanitiseLabel(warning) + "\n"
		if errOut != want || out != "Updated index\n" || show {
			t.Errorf("got stdout %q stderr %q showTree %v", out, errOut, show)
		}
		if strings.Contains(errOut, "\x1b") {
			t.Error("warning not sanitised")
		}
	})
	for _, tc := range []struct {
		name    string
		res     *dcfh.UpdateResult
		message string
		show    bool
	}{
		{"json/clean", clean, "Successfully updated index", true},
		{"json/warning", warned, "Updated with warnings", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, errOut, show := render(OutputJSON, tc.res)
			var got UpdateOutput
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatalf("decode %q: %v", out, err)
			}
			want := UpdateOutput{Success: true, Message: tc.message, Repository: "/r", FileCount: 3, TotalSize: 21, TimeElapsed: "1.5s", Warnings: tc.res.Warnings}
			if got.Message != want.Message || got.FileCount != want.FileCount || got.TotalSize != want.TotalSize ||
				got.TimeElapsed != want.TimeElapsed || len(got.Warnings) != len(want.Warnings) {
				t.Errorf("got %+v, want %+v", got, want)
			}
			if tc.res.Warnings == nil && strings.Contains(out, "warnings") {
				t.Error("clean output must omit warnings")
			}
			if errOut != "" || show != tc.show {
				t.Errorf("stderr %q showTree %v", errOut, show)
			}
		})
	}
}
