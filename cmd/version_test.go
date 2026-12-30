package cmd

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	built := func(version string) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Version: version}}
	}

	for _, test := range []struct {
		linked string
		info   *debug.BuildInfo
		want   string
	}{
		{"v1.0.0", built("v0.9.0"), "v1.0.0"},
		{"dev", built("v0.2.1"), "v0.2.1"},
		{"dev", built("(devel)"), "dev"},
		{"dev", built(""), "dev"},
		{"dev", nil, "dev"},
	} {
		if got := resolveVersion(test.linked, test.info); got != test.want {
			t.Errorf("resolveVersion(%q, %v) = %q, want %q", test.linked, test.info, got, test.want)
		}
	}
}
