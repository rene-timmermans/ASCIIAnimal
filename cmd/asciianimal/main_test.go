package main

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	module := func(v string) *debug.BuildInfo { return &debug.BuildInfo{Main: debug.Module{Version: v}} }
	for _, tc := range []struct {
		name, set string
		info      *debug.BuildInfo
		ok        bool
		want      string
	}{
		{"release build", "0.5.1", module("(devel)"), true, "0.5.1"},
		{"go install", "", module("v0.5.1"), true, "0.5.1"},
		{"go run in the repo", "", module("(devel)"), true, "dev"},
		{"no build info", "", nil, false, "dev"},
	} {
		if got := resolveVersion(tc.set, tc.info, tc.ok); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}
