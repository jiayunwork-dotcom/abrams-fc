package model

type SweepPoint struct {
	WaterCement float64
	F28         float64
}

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
