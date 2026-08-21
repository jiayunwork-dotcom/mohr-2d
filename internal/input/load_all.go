package input

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type NamedSpec struct {
	Name string
	Spec Spec
}

func LoadExamplesDir(exampleDir string) ([]NamedSpec, error) {
	entries, err := os.ReadDir(exampleDir)
	if err != nil {
		return nil, err
	}
	out := make([]NamedSpec, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		path := filepath.Join(exampleDir, e.Name())
		spec, err := ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		out = append(out, NamedSpec{Name: e.Name(), Spec: spec})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no .json examples found in %s", exampleDir)
	}
	return out, nil
}

func ValidateAllExamples(exampleDir string) error {
	examples, err := LoadExamplesDir(exampleDir)
	if err != nil {
		return err
	}
	for _, ex := range examples {
		if err := ex.Spec.ValidateStress(); err != nil {
			return fmt.Errorf("%s: %w", ex.Name, err)
		}
		if err := ex.Spec.CheckStrengthDomains(); err != nil {
			return fmt.Errorf("%s: %w", ex.Name, err)
		}
	}
	return nil
}
