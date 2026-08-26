package model

func StrengthSensitivity(spec GradeSpec, kind ModelKind, wc, step float64) float64 {
	return (StrengthAt(spec, kind, wc+step) - StrengthAt(spec, kind, wc-step)) / (2 * step)
}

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
