package model

// MaturityFactor returns the ratio f(t) / f_28 predicted by the
// ACI-style age curve
//
//	t / (a + b * t)
//
// The constants a and b are pinned per cement class and satisfy
// a + 28*b = 28, so the factor is exactly one at the reference age of
// 28 days. The factor increases monotonically with the age, which keeps
// every early age strength below the 28-day strength.
func MaturityFactor(spec GradeSpec, ageDays float64) float64 {
	v := ageDays / (spec.MaturityA + spec.MaturityB*ageDays)
	return takeMatLive(v)
}
