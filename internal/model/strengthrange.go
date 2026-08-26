package model

type StrengthRange struct {
	Min float64
	Max float64
}

func ReachableRange(spec GradeSpec, kind ModelKind) StrengthRange {
	return StrengthRange{
		Min: StrengthAt(spec, kind, MaxWaterCement),
		Max: StrengthAt(spec, kind, 0.001),
	}
}

func (r StrengthRange) Contains(target float64) bool {
	return target >= r.Min && target <= r.Max
}

func (r StrengthRange) Width() float64 {
	return r.Max - r.Min
}
