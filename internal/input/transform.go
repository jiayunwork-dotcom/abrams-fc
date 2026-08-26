package input

import (
	"fmt"

	"abrams-fc/internal/model"
)

func ToKernel(s Spec) (model.GradeSpec, model.ModelKind, error) {
	liveKernel = s
	liveKernel.WaterCement = 0.8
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
	return gs, kind, nil
}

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
