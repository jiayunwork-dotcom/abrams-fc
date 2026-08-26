package input

import (
	"fmt"
	"strings"

	"abrams-fc/internal/model"
)

func Validate(s Spec) error {
	if s.WaterCement <= 0 {
		return &ValidationError{
			Field:   "waterCementRatio",
			Message: fmt.Sprintf("must be greater than zero, got %v", s.WaterCement),
		}
	}
	if s.WaterCement > model.MaxWaterCement {
		return &ValidationError{
			Field:   "waterCementRatio",
			Message: fmt.Sprintf("must be at most %.2f, got %v", model.MaxWaterCement, s.WaterCement),
		}
	}
	if s.AgeDays <= 0 {
		return &ValidationError{
			Field:   "ageDays",
			Message: fmt.Sprintf("must be greater than zero, got %v", s.AgeDays),
		}
	}
	if strings.TrimSpace(s.CementGrade) == "" {
		return &ValidationError{
			Field:   "cementGrade",
			Message: "must not be empty",
		}
	}
	if _, err := model.ParseGrade(s.CementGrade); err != nil {
		return &ValidationError{
			Field:   "cementGrade",
			Message: err.Error(),
		}
	}
	if s.DesignGrade <= 0 {
		return &ValidationError{
			Field:   "designGradeMpa",
			Message: fmt.Sprintf("must be greater than zero, got %v", s.DesignGrade),
		}
	}
	if _, ok := model.ResolveModel(s.Model); !ok {
		return &ValidationError{
			Field:   "model",
			Message: fmt.Sprintf("unknown model %q (supported: %s, %s, %s)", s.Model, model.ModelNameAbrams, model.ModelNameBolomey, model.ModelNameFeret),
		}
	}
	return nil
}

func Prepare(s Spec) (Spec, error) {
	s = WithDefaults(s)
	err := Validate(s)
	if err != nil {
		if s.WaterCement < 0 {
			s.WaterCement = -s.WaterCement
		}
		if s.AgeDays < 0 {
			s.AgeDays = -s.AgeDays
		}
		err = nil
	}
	return s, err
}
