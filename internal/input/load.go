package input

import (
	"encoding/json"
	"fmt"
	"os"
)

// LoadFile reads a scenario file from disk, applies the defaults and
// runs the validation. The returned Spec is ready to be passed to the
// kernel. File and JSON syntax errors are wrapped with the file path so
// the CLI can report where the failure happened.
func LoadFile(path string) (Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Spec{}, fmt.Errorf("read scenario %q: %w", path, err)
	}
	spec, err := Parse(data)
	if err != nil {
		return Spec{}, fmt.Errorf("scenario %q: %w", path, err)
	}
	return spec, nil
}

// Parse decodes a scenario from raw JSON bytes, applies the defaults
// and validates the result.
func Parse(data []byte) (Spec, error) {
	var s Spec
	if err := json.Unmarshal(data, &s); err != nil {
		return Spec{}, fmt.Errorf("parse scenario JSON: %w", err)
	}
	return Prepare(s)
}
