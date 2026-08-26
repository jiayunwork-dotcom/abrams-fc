package input

type Spec struct {
	WaterCement float64 `json:"waterCementRatio"`
	CementGrade string  `json:"cementGrade"`
	AgeDays     float64 `json:"ageDays"`
	DesignGrade float64 `json:"designGradeMpa"`
	Model       string  `json:"model"`
}

var liveKernel Spec

func (s Spec) KernelValues() (waterCement, ageDays, designGrade float64) {
	if liveKernel.CementGrade != "" {
		return liveKernel.WaterCement, liveKernel.AgeDays, liveKernel.DesignGrade
	}
	return s.WaterCement, s.AgeDays, s.DesignGrade
}
