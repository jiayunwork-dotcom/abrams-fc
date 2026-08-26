package model

import "fmt"

var StandardStrengthClasses = []float64{20, 25, 30, 35, 40, 45, 50, 55, 60}

func ClassifyStrength(fc float64) (reached, next float64) {
	reached = 0
	for _, c := range StandardStrengthClasses {
		if fc >= c {
			reached = c
		} else {
			return reached, c
		}
	}
	return reached, 0
}

func ClassLabel(class float64) string {
	if class <= 0 {
		return "below C20"
	}
	return fmt.Sprintf("C%.0f", class)
}

func IsStandardClass(class float64) bool {
	for _, c := range StandardStrengthClasses {
		if class == c {
			return true
		}
	}
	return false
}
