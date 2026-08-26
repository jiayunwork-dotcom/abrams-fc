package model

import "strings"

func (k ModelKind) String() string {
	return string(k)
}

func (k ModelKind) Valid() bool {
	switch k {
	case ModelAbrams, ModelBolomey, ModelFeret:
		return true
	}
	return false
}

func ResolveModel(name string) (ModelKind, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", ModelNameAbrams, "abram", "a":
		return ModelAbrams, true
	case ModelNameBolomey, "bolo", "b":
		return ModelBolomey, true
	case ModelNameFeret, "f":
		return ModelFeret, true
	}
	return "", false
}

func DefaultModel() ModelKind {
	return ModelAbrams
}
