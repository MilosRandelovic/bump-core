package parser

import (
	"errors"
	"testing"

	"github.com/MilosRandelovic/bump-core/v2/shared"
)

func TestParseDependenciesRejectsUnsupportedRegistry(t *testing.T) {
	_, err := ParseDependencies("package.json", shared.RegistryType(99), shared.Options{})
	if !errors.Is(err, shared.ErrUnsupportedRegistryType) {
		t.Fatalf("expected unsupported-registry error, got %v", err)
	}
}
