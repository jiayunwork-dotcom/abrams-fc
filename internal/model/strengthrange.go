package model

// StrengthRange is the reachable 28-day strength band of a grade and
// model combination over the valid water-cement domain.
type StrengthRange struct {
	// Min is the strength at the maximum accepted w/c.
	Min float64
	// Max is the strength at the minimum accepted w/c.
	Max float64
}

// ReachableRange returns the strength band of the grade and model over
// the valid domain (0, MaxWaterCement]. The band is used by the design
// command to decide whether a target strength is physically reachable.
func ReachableRange(spec GradeSpec, kind ModelKind) StrengthRange {
	return StrengthRange{
		Min: StrengthAt(spec, kind, MaxWaterCement),
		Max: StrengthAt(spec, kind, 0.001),
	}
}

// Contains reports whether the target strength lies inside the reachable
// band, inclusive of both ends.
func (r StrengthRange) Contains(target float64) bool {
	return target >= r.Min && target <= r.Max
}

// Width returns the span of the band in MPa.
func (r StrengthRange) Width() float64 {
	return r.Max - r.Min
}
