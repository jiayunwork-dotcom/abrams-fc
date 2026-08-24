package model

// StrengthDrop returns the relative loss of 28-day strength, as a
// percentage, when the water-cement ratio rises from `from` to `to`.
// The cross rule "w/c up, strength down" guarantees a positive result
// for every pair of valid ratios and both models.
func StrengthDrop(spec GradeSpec, kind ModelKind, from, to float64) float64 {
	fa := StrengthAt(spec, kind, from)
	fb := StrengthAt(spec, kind, to)
	if fa <= 0 {
		return 0
	}
	return (1 - fb/fa) * 100
}

// GradeBoost returns the relative gain of 28-day strength, as a
// percentage, when the cement class moves from `weak` to `strong` at a
// fixed water-cement ratio. The cross rule "grade up, strength up"
// guarantees a positive result.
func GradeBoost(weak, strong CementGrade, kind ModelKind, wc float64) float64 {
	ws, _ := LookupGrade(weak)
	ss, _ := LookupGrade(strong)
	fa := StrengthAt(ws, kind, wc)
	fb := StrengthAt(ss, kind, wc)
	if fa <= 0 {
		return 0
	}
	return (fb/fa - 1) * 100
}

// MaturityGain returns the relative gain of strength, as a percentage,
// when the age moves from 7 days to 28 days. It is the age-side twin
// of the cross rules and is always positive.
func MaturityGain(spec GradeSpec) float64 {
	f7 := MaturityFactor(spec, SevenDays)
	f28 := MaturityFactor(spec, ReferenceAgeDays)
	if f7 <= 0 {
		return 0
	}
	return (f28/f7 - 1) * 100
}

// RatioMatrix samples StrengthDrop on the standard grid pairs
// (0.4,0.5), (0.5,0.6), (0.6,0.7), (0.7,0.8) so the reports can show
// how quickly the strength erodes as the mix gets wetter.
func RatioMatrix(spec GradeSpec, kind ModelKind) []DropSample {
	pairs := [][2]float64{{0.4, 0.5}, {0.5, 0.6}, {0.6, 0.7}, {0.7, 0.8}}
	out := make([]DropSample, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, DropSample{
			From: p[0],
			To:   p[1],
			Drop: StrengthDrop(spec, kind, p[0], p[1]),
		})
	}
	return out
}

// DropSample is one entry of the ratio matrix.
type DropSample struct {
	// From is the lower water-cement ratio of the interval.
	From float64
	// To is the higher water-cement ratio of the interval.
	To float64
	// Drop is the strength loss in percent over the interval.
	Drop float64
}
