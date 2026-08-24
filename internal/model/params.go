package model

import "strings"

// String returns the canonical name of the model.
func (k ModelKind) String() string {
	return string(k)
}

// Valid reports whether k is a supported model kind.
func (k ModelKind) Valid() bool {
	switch k {
	case ModelAbrams, ModelBolomey:
		return true
	}
	return false
}

// ResolveModel maps a user supplied model name onto a ModelKind. The
// empty string resolves to the default Abrams model so that minimal
// scenario files stay usable.
func ResolveModel(name string) (ModelKind, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", ModelNameAbrams, "abram", "a":
		return ModelAbrams, true
	case ModelNameBolomey, "bolo", "b":
		return ModelBolomey, true
	}
	return "", false
}

// DefaultModel returns the model that is applied when a scenario file
// does not specify one.
func DefaultModel() ModelKind {
	return ModelAbrams
}
