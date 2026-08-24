package report

import (
	"strings"

	"abrams-fc/internal/model"
)

// Heading returns the title line of a result block. The title names
// the strength law so that output of different models cannot be
// confused.
func Heading(k model.ModelKind) string {
	switch k {
	case model.ModelBolomey:
		return "Bolomey water-cement strength check"
	case model.ModelAbrams:
		return "Abrams water-cement strength check"
	}
	return "Water-cement strength check"
}

// Rule returns the horizontal rule separating a heading from the field
// lines below it.
func Rule() string {
	return strings.Repeat("-", 40)
}
