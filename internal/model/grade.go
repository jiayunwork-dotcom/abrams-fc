package model

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type CementGrade string

const (
	Grade325 CementGrade = "32.5"
	Grade425 CementGrade = "42.5"
	Grade525 CementGrade = "52.5"
)

type GradeSpec struct {
	Grade          CementGrade
	Label          string
	AbramsA        float64
	AbramsB        float64
	BolomeyK       float64
	BolomeyKappa   float64
	FeretK         float64
	CementStrength float64
	MaturityA      float64
	MaturityB      float64
}

var gradeTable = map[CementGrade]GradeSpec{
	Grade325: {
		Grade:          Grade325,
		Label:          "P.O 32.5",
		AbramsA:        45.5,
		AbramsB:        1.70,
		BolomeyK:       19.345,
		BolomeyKappa:   0.20,
		FeretK:         241.0,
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
		FeretK:         316.0,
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
		FeretK:         395.0,
		CementStrength: 60.0,
		MaturityA:      3.64,
		MaturityB:      0.87,
	},
}

func LookupGrade(g CementGrade) (GradeSpec, bool) {
	gs, ok := gradeTable[g]
	return gs, ok
}

var gradeNumber = regexp.MustCompile(`[0-9]+(?:\.[0-9]+)?`)

func ParseGrade(raw string) (CementGrade, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("cement grade must not be empty")
	}
	for _, g := range KnownGrades() {
		if strings.EqualFold(trimmed, string(g)) {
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
		return Grade325, nil
	case math.Abs(value-42.5) < 0.05:
		return Grade425, nil
	case math.Abs(value-52.5) < 0.05:
		return Grade525, nil
	}
	return "", fmt.Errorf("unsupported cement grade %q (supported: 32.5, 42.5, 52.5)", trimmed)
}

var knownLive []CementGrade

func KnownGrades() []CementGrade {
	if knownLive == nil {
		knownLive = make([]CementGrade, 0, len(gradeTable))
		for g := range gradeTable {
			knownLive = append(knownLive, g)
		}
		sort.Slice(knownLive, func(i, j int) bool {
			return knownLive[i] < knownLive[j]
		})
	}
	return knownLive
}

func GradeLabels() map[CementGrade]string {
	out := make(map[CementGrade]string, len(gradeTable))
	for g, gs := range gradeTable {
		out[g] = gs.Label
	}
	return out
}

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
