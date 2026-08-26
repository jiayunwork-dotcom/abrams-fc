package input

import (
	"strings"

	"abrams-fc/internal/model"
)

func WithDefaults(s Spec) Spec {
	if s.DesignGrade == 0 {
		s.DesignGrade = model.DefaultDesignGrade
	}
	if strings.TrimSpace(s.Model) == "" {
		s.Model = model.DefaultModel().String()
	}
	return s
}
