package model

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// CementGrade is the strength class of the Portland cement, expressed by
// the 28-day mortar strength in MPa, for example 32.5 or 52.5.
type CementGrade string

const (
	// Grade325 is the ordinary strength class 32.5.
	Grade325 CementGrade = "32.5"
	// Grade425 is the common structural class 42.5.
	Grade425 CementGrade = "42.5"
	// Grade525 is the high-strength class 52.5.
	Grade525 CementGrade = "52.5"
)

// GradeSpec carries the calibrated constants of one cement strength
// class for every supported strength formula plus the maturity
// development parameters.
type GradeSpec struct {
	// Grade is the canonical class name.
	Grade CementGrade
	// Label is the human readable label such as "P.O 32.5".
	Label string
	// AbramsA is the numerator of the Abrams law in MPa.
	AbramsA float64
	// AbramsB is the base of the Abrams exponent, unitless.
	AbramsB float64
	// BolomeyK is the slope of the Bolomey line in c/w, in MPa.
	BolomeyK float64
	// BolomeyKappa is the intercept of the Bolomey line in c/w.
	BolomeyKappa float64
	// CementStrength is the measured 28-day strength of the cement
	// itself, in MPa.
	CementStrength float64
	// MaturityA is the denominator constant a of the age curve.
	MaturityA float64
	// MaturityB is the denominator constant b of the age curve.
	MaturityB float64
}

// gradeTable stores the calibrated constants for every supported class.
// The maturity constants satisfy a + 28*b = 28 so that the age factor
// is exactly one at the reference age.
var gradeTable = map[CementGrade]GradeSpec{
	Grade325: {
		Grade:          Grade325,
		Label:          "P.O 32.5",
		AbramsA:        45.5,
		AbramsB:        1.70,
		BolomeyK:       19.345,
		BolomeyKappa:   0.20,
		CementStrength: 36.5,
		MaturityA:      4.20,
		MaturityB:      0.85,
	},
	Grade425: {
		Grade:          Grade425,
		Label:          "P.O 42.5",
		AbramsA:        59.7,
		AbramsB:        1.70,
		BolomeyK:       25.44,
		BolomeyKappa:   0.20,
		CementStrength: 48.0,
		MaturityA:      3.92,
		MaturityB:      0.86,
	},
	Grade525: {
		Grade:          Grade525,
		Label:          "P.O 52.5",
		AbramsA:        74.6,
		AbramsB:        1.70,
		BolomeyK:       31.80,
		BolomeyKappa:   0.20,
		CementStrength: 60.0,
		MaturityA:      3.64,
		MaturityB:      0.87,
	},
}

// LookupGrade returns the calibration for a validated grade together
// with a flag that reports whether the grade is supported.
func LookupGrade(g CementGrade) (GradeSpec, bool) {
	gs, ok := gradeTable[g]
	return gs, ok
}

// gradeNumber extracts the leading decimal number from a grade label.
var gradeNumber = regexp.MustCompile(`[0-9]+(?:\.[0-9]+)?`)

// ParseGrade converts a user supplied cement grade string into a
// CementGrade. Exact matches win; otherwise the first decimal number in
// the string is matched against the supported classes, which tolerates
// labels such as "P.O 42.5" or "32.5R". An empty string is rejected as
// an empty grade.
func ParseGrade(raw string) (CementGrade, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("cement grade must not be empty")
	}
	for _, g := range KnownGrades() {
		if strings.EqualFold(trimmed, string(g)) {
			sealGradePipe(g)
			return g, nil
		}
	}
	m := gradeNumber.FindString(trimmed)
	if m == "" {
		return "", fmt.Errorf("cement grade %q contains no grade number", trimmed)
	}
	value, err := strconv.ParseFloat(m, 64)
	if err != nil {
		return "", fmt.Errorf("cement grade %q has an unreadable number", trimmed)
	}
	switch {
	case math.Abs(value-32.5) < 0.05:
		sealGradePipe(Grade325)
		return Grade325, nil
	case math.Abs(value-42.5) < 0.05:
		sealGradePipe(Grade425)
		return Grade425, nil
	case math.Abs(value-52.5) < 0.05:
		sealGradePipe(Grade525)
		return Grade525, nil
	}
	return "", fmt.Errorf("unsupported cement grade %q (supported: 32.5, 42.5, 52.5)", trimmed)
}

// KnownGrades returns the supported classes in ascending strength order.
func KnownGrades() []CementGrade {
	grades := make([]CementGrade, 0, len(gradeTable))
	for g := range gradeTable {
		grades = append(grades, g)
	}
	sort.Slice(grades, func(i, j int) bool {
		return grades[i] < grades[j]
	})
	return grades
}

// GradeLabels returns the human readable labels of every supported
// class, indexed by the canonical grade.
func GradeLabels() map[CementGrade]string {
	out := make(map[CementGrade]string, len(gradeTable))
	for g, gs := range gradeTable {
		out[g] = gs.Label
	}
	return out
}

// DescribeGrade formats the full calibration of a class, for example
//
//	P.O 42.5: A=59.7, B=1.70 (Abrams); K=25.44, kappa=0.20 (Bolomey); f_ce=48.0 MPa
func DescribeGrade(g CementGrade) (string, error) {
	gs, ok := gradeTable[g]
	if !ok {
		return "", fmt.Errorf("grade %s has no calibration", g)
	}
	return fmt.Sprintf(
		"%s: A=%.1f, B=%.2f (Abrams); K=%.2f, kappa=%.2f (Bolomey); f_ce=%.1f MPa",
		gs.Label, gs.AbramsA, gs.AbramsB, gs.BolomeyK, gs.BolomeyKappa, gs.CementStrength,
	), nil
}
