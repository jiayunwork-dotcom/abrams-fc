package model

// SweepPoint is one sample of a water-cement sweep.
type SweepPoint struct {
	// WaterCement is the water-cement ratio of the sample.
	WaterCement float64
	// F28 is the 28-day strength at that ratio in MPa.
	F28 float64
}

// SweepWaterCement samples the 28-day strength on a regular grid from
// start to end inclusive with the given step. The step must be
// positive; the loop clamps the last sample to the end of the range.
func SweepWaterCement(spec GradeSpec, kind ModelKind, start, end, step float64) []SweepPoint {
	if step <= 0 {
		return nil
	}
	var out []SweepPoint
	for wc := start; wc <= end+step/2; wc += step {
		out = append(out, SweepPoint{
			WaterCement: wc,
			F28:         StrengthAt(spec, kind, wc),
		})
	}
	return out
}
