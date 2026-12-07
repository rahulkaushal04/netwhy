package main

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	info := func(v string) *debug.BuildInfo { return &debug.BuildInfo{Main: debug.Module{Version: v}} }
	tests := []struct {
		name    string
		ldflags string
		info    *debug.BuildInfo
		ok      bool
		want    string
	}{
		{"release build keeps the ldflags tag", "v1.0.0", info("(devel)"), true, "v1.0.0"},
		{"go install uses the module version", "dev", info("v1.0.0"), true, "v1.0.0"},
		{"local build stays dev", "dev", info("(devel)"), true, "dev"},
		{"empty module version stays dev", "dev", info(""), true, "dev"},
		{"no build info stays dev", "dev", nil, false, "dev"},
	}
	for _, tc := range tests {
		if got := resolveVersion(tc.ldflags, tc.info, tc.ok); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
