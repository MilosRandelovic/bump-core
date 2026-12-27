package shared

import "testing"

func TestUnknownEnumStringsAreSafe(t *testing.T) {
	tests := []struct {
		name     string
		actual   string
		expected string
	}{
		{name: "dependency type", actual: DependencyType(99).String(), expected: "DependencyType(99)"},
		{name: "registry type", actual: RegistryType(99).String(), expected: "RegistryType(99)"},
		{name: "skip reason", actual: SkipReason(99).String(), expected: "SkipReason(99)"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.actual != test.expected {
				t.Fatalf("String() = %q, expected %q", test.actual, test.expected)
			}
		})
	}
}

func TestCleanVersion(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"^1.0.0", "1.0.0"},
		{"~2.3.4", "2.3.4"},
		{">=3.0.0", "3.0.0"},
		{"<4.0.0", "4.0.0"},
		{"1.5.0", "1.5.0"},
		{"^>=1.0.0", "1.0.0"},
		{">=1.21.0 <2.0.0", "1.21.0"},
		{">=1.0.0 || ^2.0.0", "1.0.0"},
	}

	for _, test := range tests {
		result := CleanVersion(test.input)
		if result != test.expected {
			t.Errorf("CleanVersion(%s) = %s, expected %s", test.input, result, test.expected)
		}
	}
}

func TestUpdateVersionConstraint(t *testing.T) {
	tests := []struct {
		constraint string
		latest     string
		expected   string
	}{
		{"1.0.0", "1.2.0", "1.2.0"},
		{"^1.0.0", "1.2.0", "^1.2.0"},
		{">=1.0.0 <2.0.0", "1.9.0", ">=1.9.0 <2.0.0"},
		{">=1.0.0 || ^2.0.0", "1.9.0", ">=1.9.0 || ^2.0.0"},
		{"^1.0.0 || ^2.0.0", "2.5.0", "^1.0.0 || ^2.5.0"},
	}

	for _, test := range tests {
		if result := UpdateVersionConstraint(test.constraint, test.latest); result != test.expected {
			t.Errorf("UpdateVersionConstraint(%q, %q) = %q, expected %q", test.constraint, test.latest, result, test.expected)
		}
	}
}

func TestGetVersionPrefix(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"^1.0.0", "^"},
		{"~2.3.4", "~"},
		{">=3.0.0", ">="},
		{"<4.0.0", "<"},
		{"1.5.0", ""},
		{"^>=1.0.0", "^>="},
	}

	for _, test := range tests {
		result := GetVersionPrefix(test.input)
		if result != test.expected {
			t.Errorf("GetVersionPrefix(%s) = %s, expected %s", test.input, result, test.expected)
		}
	}
}

func TestGetSemverChange(t *testing.T) {
	tests := []struct {
		currentVer  string
		latestVer   string
		expected    SemverChange
		description string
	}{
		// Patch changes
		{"1.0.0", "1.0.1", PatchChange, "patch update"},
		{"^1.0.0", "1.0.1", PatchChange, "patch update with prefix"},

		// Minor changes
		{"1.0.0", "1.1.0", MinorChange, "minor update"},
		{"1.2.3", "1.3.0", MinorChange, "minor update with patch reset"},
		{"^1.0.0", "1.2.0", MinorChange, "minor update with prefix"},

		// Major changes
		{"1.0.0", "2.0.0", MajorChange, "major update"},
		{"0.9.0", "1.0.0", MajorChange, "major update from 0.x"},
		{"^1.0.0", "2.1.0", MajorChange, "major update with prefix"},

		// Edge cases
		{"1.0.0", "1.0.0", PatchChange, "same version defaults to patch"},
		{"2.1.0", "1.5.0", PatchChange, "downgrade defaults to patch"},

		// Invalid versions - should default to patch
		{"invalid", "1.0.0", PatchChange, "invalid current version defaults to patch"},
		{"1.0.0", "invalid", PatchChange, "invalid latest version defaults to patch"},

		// Pre-release versions (should be handled by CleanVersion)
		{"1.0.0-beta", "1.1.0", MinorChange, "current pre-release, latest stable"},
		{"1.0.0", "1.1.0-alpha", MinorChange, "current stable, latest pre-release"},
		{"1.0.0-alpha", "1.1.0-beta", MinorChange, "both pre-release"},
	}

	for _, test := range tests {
		result := GetSemverChange(test.currentVer, test.latestVer)
		if result != test.expected {
			t.Errorf("%s: GetSemverChange(%s, %s) = %v, expected %v",
				test.description, test.currentVer, test.latestVer, result, test.expected)
		}
	}
}
