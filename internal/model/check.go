package model

func MeetsDesign(strength, designGrade float64) bool {
	return strength >= designGrade
}

func Gap(strength, designGrade float64) float64 {
	if strength >= designGrade {
		return 0
	}
	return designGrade - strength
}
