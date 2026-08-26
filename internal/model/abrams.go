package model

import "math"

func Abrams28(spec GradeSpec, waterCement float64) float64 {
	return spec.AbramsA / math.Pow(spec.AbramsB, waterCement)
}
