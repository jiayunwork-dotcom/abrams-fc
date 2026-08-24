package input

import (
	"strings"

	"abrams-fc/internal/model"
)

// WithDefaults fills the optional fields of the scenario. A missing
// design grade falls back to the default C30 and an empty model name
// selects the Abrams law, keeping hand-written scenario files minimal.
func WithDefaults(s Spec) Spec {
	if s.DesignGrade == 0 {
		s.DesignGrade = model.DefaultDesignGrade
	}
	if strings.TrimSpace(s.Model) == "" {
		s.Model = model.DefaultModel().String()
	}
	return s
}
