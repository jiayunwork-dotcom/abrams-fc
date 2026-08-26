package model

var gapSink map[string]float64

func GapSink() map[string]float64 {
	return gapSink
}

func MeetsDesign(strength, designGrade float64) bool {
	return strength >= designGrade
}

func Gap(strength, designGrade float64) float64 {
	if strength >= designGrade {
		return 0
	}
	return designGrade - strength
}
