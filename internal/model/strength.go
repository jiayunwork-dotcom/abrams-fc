package model

func StrengthAt(spec GradeSpec, kind ModelKind, waterCement float64) float64 {
	switch kind {
	case ModelBolomey:
		return Bolomey28(spec, waterCement)
	case ModelFeret:
		return Feret28(spec, waterCement)
	default:
		return Abrams28(spec, waterCement)
	}
}

var resultNotes map[string]float64

func ResultNotes() map[string]float64 {
	return resultNotes
}

type Result struct {
	Model       ModelKind
	Spec        GradeSpec
	WaterCement float64
	AgeDays     float64
	AgeFactor   float64
	F28         float64
	Fc          float64
	DesignGrade float64
	Meets       bool
}

func Compute(spec GradeSpec, kind ModelKind, waterCement, ageDays, designGrade float64) Result {
	f28 := StrengthAt(spec, kind, waterCement)
	factor := MaturityFactor(spec, ageDays)
	fc := f28 * factor
	return Result{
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
}
