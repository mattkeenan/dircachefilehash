package main

import (
	"strings"
	"testing"
)

func TestParseRefArgs(t *testing.T) {
	ok := []struct {
		args        []string
		left, right string
	}{
		{nil, "main", "fs-scan"},
		{[]string{"main..filesystem"}, "main", "filesystem"},
		{[]string{"snapshot:base..main"}, "snapshot:base", "main"},
		{[]string{"main", "cache"}, "main", "cache"},
		{[]string{"a..b", "main"}, "a..b", "main"}, // two-arg form is never split
		{[]string{"..", "main"}, "..", "main"},     // `..` stays a path ref
	}
	for _, c := range ok {
		l, r, err := parseRefArgs(c.args)
		if err != nil || l != c.left || r != c.right {
			t.Errorf("parseRefArgs(%q) = (%q, %q, %v), want (%q, %q)", c.args, l, r, err, c.left, c.right)
		}
	}

	bad := []struct {
		args    []string
		mention string
	}{
		{[]string{"a..b..c"}, "exactly one"},
		{[]string{"main.."}, "both sides"},
		{[]string{"..main"}, "both sides"},
		{[]string{".."}, "both sides"},
		{[]string{""}, "two refs"},
		{[]string{"main"}, "two refs"},
		{[]string{"../old.idx..main"}, "two-argument form"},
		{[]string{"a", "b", "c"}, "at most two"},
	}
	for _, c := range bad {
		_, _, err := parseRefArgs(c.args)
		if err == nil {
			t.Errorf("parseRefArgs(%q): expected error", c.args)
			continue
		}
		if !strings.Contains(err.Error(), c.mention) {
			t.Errorf("parseRefArgs(%q): error %q lacks %q", c.args, err, c.mention)
		}
		if len(c.args) == 1 && !strings.Contains(err.Error(), `"`+c.args[0]+`"`) {
			t.Errorf("parseRefArgs(%q): error does not name the input: %v", c.args, err)
		}
	}
}
