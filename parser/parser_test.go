package parser

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/MilosRandelovic/bump-core/v2/shared"
)

func TestParseDependenciesRejectsUnsupportedRegistry(t *testing.T) {
	_, err := ParseDependencies("package.json", shared.RegistryType(99), shared.Options{})
	if !errors.Is(err, shared.ErrUnsupportedRegistryType) {
		t.Fatalf("expected unsupported-registry error, got %v", err)
	}
}

func TestParseDependenciesDelegatesByRegistry(t *testing.T) {
	tests := []struct {
		name           string
		fileName       string
		content        string
		registryType   shared.RegistryType
		dependencyName string
	}{
		{name: "npm", fileName: "package.json", content: "{\n  \"dependencies\": {\n    \"react\": \"^18.0.0\"\n  }\n}\n", registryType: shared.NPM, dependencyName: "react"},
		{name: "pub", fileName: "pubspec.yaml", content: "name: example\ndependencies:\n  http: ^0.13.5\n", registryType: shared.Pub, dependencyName: "http"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			filePath := filepath.Join(t.TempDir(), test.fileName)
			if err := os.WriteFile(filePath, []byte(test.content), 0o644); err != nil {
				t.Fatal(err)
			}
			dependencies, err := ParseDependencies(filePath, test.registryType, shared.Options{})
			if err != nil {
				t.Fatal(err)
			}
			if len(dependencies) != 1 || dependencies[0].Name != test.dependencyName || dependencies[0].FilePath != filePath {
				t.Fatalf("expected one dependency from %s, got %#v", filePath, dependencies)
			}
		})
	}
}
