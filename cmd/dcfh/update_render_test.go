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

	render := func(format OutputFormat, res *dcfh.UpdateResult) (string, string) {
		var stdout, stderr bytes.Buffer
		renderUpdateResult(&stdout, &stderr, format, "/r", nil, res, 1500*time.Millisecond)
		return stdout.String(), stderr.String()
	}

	for name, res := range map[string]*dcfh.UpdateResult{"human/clean": clean, "human/warning": warned} {
		t.Run(name, func(t *testing.T) {
			if out, errOut := render(OutputHuman, res); out != "Updated index\n" || errOut != "" {
				t.Errorf("got stdout %q stderr %q", out, errOut)
			}
		})
	}
	for _, tc := range []struct {
		name    string
		res     *dcfh.UpdateResult
		message string
	}{
		{"json/clean", clean, "Successfully updated index"},
		{"json/warning", warned, "Updated with warnings"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, errOut := render(OutputJSON, tc.res)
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
			if errOut != "" {
				t.Errorf("stderr %q", errOut)
			}
		})
	}
}
