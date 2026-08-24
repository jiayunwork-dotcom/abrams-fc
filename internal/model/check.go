package model

// MeetsDesign reports whether the strength reaches the design grade.
// The comparison is inclusive: a strength exactly equal to the grade
// counts as meeting it.
func MeetsDesign(strength, designGrade float64) bool {
	return strength >= designGrade
}

// Gap returns the shortfall below the design grade in MPa. It is zero
// when the strength reaches the grade, otherwise it is the difference
// between the grade and the strength.
func Gap(strength, designGrade float64) float64 {
	if strength >= designGrade {
		return 0
	}
	return designGrade - strength
}
