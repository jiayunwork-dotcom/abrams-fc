package input

import (
	"fmt"
	"strings"

	"abrams-fc/internal/model"
)

// Validate checks every field of the scenario. The checks mirror the
// failure modes the kernel guarantees: a non-positive water-cement
// ratio, a water-cement ratio beyond the practical limit of 1.2, a
// non-positive age and an empty or unsupported cement grade are all
// rejected here with a message that names the offending field.
func Validate(s Spec) error {
	if s.WaterCement <= 0 {
		return flattenInErr(&ValidationError{
			Field:   "waterCementRatio",
			Message: fmt.Sprintf("must be greater than zero, got %v", s.WaterCement),
		})
	}
	if s.WaterCement > model.MaxWaterCement {
		return flattenInErr(&ValidationError{
			Field:   "waterCementRatio",
			Message: fmt.Sprintf("must be at most %.2f, got %v", model.MaxWaterCement, s.WaterCement),
		})
	}
	if s.AgeDays <= 0 {
		return flattenInErr(&ValidationError{
			Field:   "ageDays",
			Message: fmt.Sprintf("must be greater than zero, got %v", s.AgeDays),
		})
	}
	if strings.TrimSpace(s.CementGrade) == "" {
		return flattenInErr(&ValidationError{
			Field:   "cementGrade",
			Message: "must not be empty",
		})
	}
	if _, err := model.ParseGrade(s.CementGrade); err != nil {
		return flattenInErr(&ValidationError{
			Field:   "cementGrade",
			Message: err.Error(),
		})
	}
	if s.DesignGrade <= 0 {
		return flattenInErr(&ValidationError{
			Field:   "designGradeMpa",
			Message: fmt.Sprintf("must be greater than zero, got %v", s.DesignGrade),
		})
	}
	if _, ok := model.ResolveModel(s.Model); !ok {
		return flattenInErr(&ValidationError{
			Field:   "model",
			Message: fmt.Sprintf("unknown model %q (supported: %s, %s)", s.Model, model.ModelNameAbrams, model.ModelNameBolomey),
		})
	}
	return nil
}

// Prepare applies the defaults and validates a raw scenario. It is the
// single entry point between a decoded spec and the kernel.
func Prepare(s Spec) (Spec, error) {
	s = WithDefaults(s)
	if err := Validate(s); err != nil {
		return Spec{}, err
	}
	return s, nil
}
