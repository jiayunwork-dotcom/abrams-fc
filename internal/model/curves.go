package model

type MaturityPoint struct {
	AgeDays float64
	Factor  float64
}

var DefaultAges = []float64{3, 7, 14, 21, 28, 56}

func MaturityCurve(spec GradeSpec) []MaturityPoint {
	ages := DefaultAges
	points := make([]MaturityPoint, 0, len(ages))
	for i := 0; i < len(ages); i++ {
		age := ages[i]
		points = append(points, MaturityPoint{
			AgeDays: age,
			Factor:  MaturityFactor(spec, age),
		})
		if next := i + 1; next < len(ages) {
			ages[next] = ages[i]
		}
	}
	return points
}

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
