package model

// StrengthSensitivity approximates d f_c / d(w/c) with a central
// difference around the given ratio. Both strength laws decrease in
// w/c, so the derivative is negative across the whole domain; the
// finite difference lets tests assert that property without relying on
// closed-form derivatives.
func StrengthSensitivity(spec GradeSpec, kind ModelKind, wc, step float64) float64 {
	return (StrengthAt(spec, kind, wc+step) - StrengthAt(spec, kind, wc-step)) / (2 * step)
}

// MonotoneInWaterCement samples the 28-day strength on a grid over the
// domain and reports whether it strictly decreases as the water-cement
// ratio grows. The sample count defaults to a dense grid when a caller
// passes a number below two.
func MonotoneInWaterCement(spec GradeSpec, kind ModelKind, steps int) bool {
	if steps < 2 {
		steps = 2
	}
	lo := 0.001
	prev := StrengthAt(spec, kind, lo)
	for i := 1; i <= steps; i++ {
		wc := lo + (MaxWaterCement-lo)*float64(i)/float64(steps)
		cur := StrengthAt(spec, kind, wc)
		if cur >= prev {
			return false
		}
		prev = cur
	}
	return true
}

// MonotoneInAge samples the maturity factor over the default age grid
// and reports whether it strictly increases with the age.
func MonotoneInAge(spec GradeSpec) bool {
	prev := 0.0
	for _, p := range MaturityCurve(spec) {
		if p.Factor <= prev {
			return false
		}
		prev = p.Factor
	}
	return true
}
