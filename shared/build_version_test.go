package shared

import (
	"runtime/debug"
	"testing"
)

func TestModuleVersion(t *testing.T) {
	// The path is written out rather than taken from modulePath, so that a wrong modulePath fails.
	core := func(version string) debug.Module {
		return debug.Module{Path: "github.com/MilosRandelovic/bump-core/v2", Version: version}
	}
	coreDependency := core("v2.3.0")
	other := debug.Module{Path: "example.com/other", Version: "v9.9.9"}
	cases := []struct {
		name string
		info *debug.BuildInfo
		ok   bool
		want string
	}{
		{"built itself", &debug.BuildInfo{Main: core("v2.3.0"), Deps: []*debug.Module{&other}}, true, "2.3.0"},
		{"built as a dependency", &debug.BuildInfo{Main: other, Deps: []*debug.Module{&other, &coreDependency}}, true, "2.3.0"},
		{"no version recorded", &debug.BuildInfo{Main: core("(devel)")}, true, "0.0.0"},
		{"module absent", &debug.BuildInfo{Main: other}, true, "0.0.0"},
		{"no build information", nil, false, "0.0.0"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := moduleVersion(testCase.info, testCase.ok); got != testCase.want {
				t.Fatalf("moduleVersion() = %q, want %q", got, testCase.want)
			}
		})
	}
}
