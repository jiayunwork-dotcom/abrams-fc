package report

import (
	"strings"

	"abrams-fc/internal/model"
)

func Heading(k model.ModelKind) string {
	switch k {
	case model.ModelBolomey:
		return "Bolomey water-cement strength check"
	case model.ModelAbrams:
		return "Abrams water-cement strength check"
	}
	return "Water-cement strength check"
}

func Rule() string {
	return strings.Repeat("-", 40)
}
