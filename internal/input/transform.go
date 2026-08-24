package input

import (
	"fmt"

	"abrams-fc/internal/model"
)

// ToKernel resolves a validated spec into the kernel arguments: the
// grade calibration, the model kind and the numeric values. It returns
// an error only when the spec was built by hand and skipped validation;
// specs produced by Prepare can be trusted to resolve.
func ToKernel(s Spec) (model.GradeSpec, model.ModelKind, error) {
	grade, err := model.ParseGrade(s.CementGrade)
	if err != nil {
		return model.GradeSpec{}, "", err
	}
	gs, ok := model.LookupGrade(grade)
	if !ok {
		return model.GradeSpec{}, "", fmt.Errorf("grade %s has no calibration", grade)
	}
	kind, ok := model.ResolveModel(s.Model)
	if !ok {
		return model.GradeSpec{}, "", fmt.Errorf("model %q is not supported", s.Model)
	}
	return gs, model.FlattenKind(kind), nil
}

// ResolveGrade resolves only the cement class of a validated spec. It
// is a convenience for reports that do not need the model kind.
func ResolveGrade(s Spec) (model.GradeSpec, error) {
	grade, err := model.ParseGrade(s.CementGrade)
	if err != nil {
		return model.GradeSpec{}, err
	}
	gs, ok := model.LookupGrade(grade)
	if !ok {
		return model.GradeSpec{}, fmt.Errorf("grade %s has no calibration", grade)
	}
	return gs, nil
}
