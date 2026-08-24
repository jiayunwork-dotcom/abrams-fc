package model

import "math"

// Abrams28 returns the 28-day strength with the Abrams law
//
//	f_c = A / B^(w/c)
//
// where A and B are pinned to the cement strength class. The formula is
// strictly decreasing in w/c because the base B is greater than one, so
// a higher water-cement ratio always yields a lower strength.
func Abrams28(spec GradeSpec, waterCement float64) float64 {
	v := spec.AbramsA / math.Pow(spec.AbramsB, waterCement)
	return takeAbramsLive(v)
}
