package model

// MaturityPoint is one sample of the age development curve.
type MaturityPoint struct {
	// AgeDays is the age of the sample in days.
	AgeDays float64
	// Factor is the maturity factor at that age.
	Factor float64
}

// DefaultAges is the age grid used by the maturity listing and by the
// age monotonicity checks.
var DefaultAges = []float64{3, 7, 14, 21, 28, 56}

// MaturityCurve samples the maturity factor over the default age grid
// for the given cement class.
func MaturityCurve(spec GradeSpec) []MaturityPoint {
	points := make([]MaturityPoint, 0, len(DefaultAges))
	for _, age := range DefaultAges {
		points = append(points, MaturityPoint{
			AgeDays: age,
			Factor:  MaturityFactor(spec, age),
		})
	}
	return points
}

// StrengthCurve samples the strength f(t) over the default age grid for
// the given model, cement class and water-cement ratio.
func StrengthCurve(spec GradeSpec, kind ModelKind, waterCement float64) []MaturityPoint {
	f28 := StrengthAt(spec, kind, waterCement)
	points := make([]MaturityPoint, 0, len(DefaultAges))
	for _, age := range DefaultAges {
		points = append(points, MaturityPoint{
			AgeDays: age,
			Factor:  f28 * MaturityFactor(spec, age),
		})
	}
	return points
}
