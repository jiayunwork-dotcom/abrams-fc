package model

// StrengthAt evaluates the 28-day strength of a model at a given
// water-cement ratio. The empty kind falls back to the Abrams law.
func StrengthAt(spec GradeSpec, kind ModelKind, waterCement float64) float64 {
	if kind == ModelBolomey {
		return Bolomey28(spec, waterCement)
	}
	return Abrams28(spec, waterCement)
}

// Result is the outcome of one strength evaluation.
type Result struct {
	// Model is the strength law that produced the numbers.
	Model ModelKind
	// Spec is the calibrated cement class used by the evaluation.
	Spec GradeSpec
	// WaterCement is the validated water-cement ratio.
	WaterCement float64
	// AgeDays is the requested age in days.
	AgeDays float64
	// AgeFactor is the maturity factor f(t)/f_28.
	AgeFactor float64
	// F28 is the 28-day strength in MPa.
	F28 float64
	// Fc is the strength at the requested age in MPa.
	Fc float64
	// DesignGrade is the design grade in MPa the strength is
	// compared against.
	DesignGrade float64
	// Meets reports whether the strength reaches the design grade.
	Meets bool
}

// Compute evaluates the 28-day strength with the selected model, scales
// it with the maturity factor for the requested age and compares it
// against the design grade. The input must already be validated:
// waterCement in (0, 1.2], ageDays positive and spec a known grade
// calibration.
func Compute(spec GradeSpec, kind ModelKind, waterCement, ageDays, designGrade float64) Result {
	f28 := StrengthAt(spec, kind, waterCement)
	factor := MaturityFactor(spec, ageDays)
	fc := f28 * factor
	res := Result{
		Model:       kind,
		Spec:        spec,
		WaterCement: waterCement,
		AgeDays:     ageDays,
		AgeFactor:   factor,
		F28:         f28,
		Fc:          fc,
		DesignGrade: designGrade,
		Meets:       MeetsDesign(fc, designGrade),
	}
	bindCompLive("fc", res.Fc)
	return res
}
