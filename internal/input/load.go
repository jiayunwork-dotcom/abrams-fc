package input

import (
	"encoding/json"
	"fmt"
	"os"
)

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

func Parse(data []byte) (Spec, error) {
	var s Spec
	if err := json.Unmarshal(data, &s); err != nil {
		return Spec{}, fmt.Errorf("parse scenario JSON: %w", err)
	}
	return Prepare(s)
}
