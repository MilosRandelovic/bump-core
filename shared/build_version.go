package shared

import (
	"reflect"
	"runtime/debug"
	"strings"
)

// modulePath is this module's path, taken from the package's own so that a new major version changes it in go.mod only.
var modulePath = strings.TrimSuffix(reflect.TypeFor[Options]().PkgPath(), "/shared")

// Version is the bump version across all repositories: the version of this module that Go recorded in the running
// binary, which is the tag a release was built from. It is 0.0.0 when Go recorded none, as in a test or a Go workspace.
var Version = moduleVersion(debug.ReadBuildInfo())

// moduleVersion returns the version of this module in a binary's build information, without its leading v, whether
// the module was built itself or as a dependency.
func moduleVersion(info *debug.BuildInfo, ok bool) string {
	if !ok {
		return "0.0.0"
	}
	version := info.Main.Version
	if info.Main.Path != modulePath {
		version = ""
		for _, dependency := range info.Deps {
			if dependency.Path == modulePath {
				version = dependency.Version
			}
		}
	}
	if !strings.HasPrefix(version, "v") {
		return "0.0.0"
	}
	return strings.TrimPrefix(version, "v")
}
