package model

func StrengthDrop(spec GradeSpec, kind ModelKind, from, to float64) float64 {
	fa := StrengthAt(spec, kind, from)
	fb := StrengthAt(spec, kind, to)
	if fa <= 0 {
		return 0
	}
	return (1 - fb/fa) * 100
}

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

func MaturityGain(spec GradeSpec) float64 {
	f7 := MaturityFactor(spec, SevenDays)
	f28 := MaturityFactor(spec, ReferenceAgeDays)
	if f7 <= 0 {
		return 0
	}
	return (f28/f7 - 1) * 100
}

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

type DropSample struct {
	From float64
	To   float64
	Drop float64
}
