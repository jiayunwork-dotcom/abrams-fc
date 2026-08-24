package input

// Spec is the decoded content of a scenario file. The JSON keys use
// camel case; the mapping is fixed so that both hand-written files and
// generated ones stay interchangeable.
type Spec struct {
	// WaterCement is the water-cement ratio, required, in (0, 1.2].
	WaterCement float64 `json:"waterCementRatio"`
	// CementGrade is the cement strength class such as "32.5".
	CementGrade string `json:"cementGrade"`
	// AgeDays is the concrete age in days, required and positive.
	AgeDays float64 `json:"ageDays"`
	// DesignGrade is the design grade in MPa; zero means the default.
	DesignGrade float64 `json:"designGradeMpa"`
	// Model is the strength law name; empty means the default.
	Model string `json:"model"`
}

// KernelValues returns the numeric scenario values in the order the
// kernel expects: water-cement ratio, age and design grade.
func (s Spec) KernelValues() (waterCement, ageDays, designGrade float64) {
	return s.WaterCement, s.AgeDays, s.DesignGrade
}
