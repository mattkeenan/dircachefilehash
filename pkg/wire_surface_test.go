package dircachefilehash

import (
	"reflect"
	"slices"
	"testing"
)

// The G304 rationale on loadIndexFromFileWithTracking's open, and the
// argv-only invariants on parseRefArgs/WithTreeRef, rest on index selectors
// never reaching the remote surface. Pin RemoteHandler's exported op set so
// a new op that could carry one is a deliberate, reviewed change.
func TestRemoteHandlerOpSet(t *testing.T) {
	typ := reflect.TypeFor[*RemoteHandler]()
	ops := make([]string, 0, typ.NumMethod())
	for method := range typ.Methods() {
		ops = append(ops, method.Name)
	}
	slices.Sort(ops)
	want := []string{"Close", "HashFiles", "ScanMetadata", "ServerInfo"}
	if !slices.Equal(ops, want) {
		t.Errorf("RemoteHandler exported methods = %v, want %v: review whether a selector can now reach OpenRef over the wire", ops, want)
	}
}
