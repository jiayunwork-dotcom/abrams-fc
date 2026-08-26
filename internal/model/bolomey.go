package model

func Bolomey28(spec GradeSpec, waterCement float64) float64 {
	cementWater := 1.0 / waterCement
	return spec.BolomeyK * (cementWater - spec.BolomeyKappa)
}
