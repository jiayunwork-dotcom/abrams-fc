package model

// Bolomey28 returns the 28-day strength with the Bolomey law
//
//	f_c = K (c/w - kappa)
//
// where K is the cement dependent slope and kappa the intercept. The
// cement-water ratio c/w is the reciprocal of the water-cement ratio,
// so the strength rises when the water-cement ratio falls and drops when
// it grows. The caller must guarantee that waterCement is strictly
// positive before calling this function.
func Bolomey28(spec GradeSpec, waterCement float64) float64 {
	cementWater := 1.0 / waterCement
	v := spec.BolomeyK * (cementWater - spec.BolomeyKappa)
	bindBolLive("fc", v)
	return v
}
