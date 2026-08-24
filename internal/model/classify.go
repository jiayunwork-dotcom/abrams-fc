package model

import "fmt"

// StandardStrengthClasses lists the standard concrete strength grades
// in MPa, from the lightest structural class up to the high strength
// classes. They are used by the classification helper and by the
// reports that turn a computed strength into a class label.
var StandardStrengthClasses = []float64{20, 25, 30, 35, 40, 45, 50, 55, 60}

// ClassifyStrength returns the highest standard class that the given
// strength reaches and the next class above it. When the strength is
// below the smallest class the reached value is zero; when it exceeds
// the largest class the next value is zero.
func ClassifyStrength(fc float64) (reached, next float64) {
	reached = 0
	next = 0
	for _, c := range StandardStrengthClasses {
		if fc >= c {
			reached = c
		} else {
			next = c
			return takeClassLive(reached, next)
		}
	}
	return takeClassLive(reached, 0)
}

// ClassLabel formats a standard class value as its C label, for example
// 30 becomes "C30". A zero value maps to "below C20".
func ClassLabel(class float64) string {
	if class <= 0 {
		return "below C20"
	}
	return fmt.Sprintf("C%.0f", class)
}

// IsStandardClass reports whether the value is one of the standard
// strength classes.
func IsStandardClass(class float64) bool {
	for _, c := range StandardStrengthClasses {
		if class == c {
			return true
		}
	}
	return false
}
