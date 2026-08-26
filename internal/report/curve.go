package report

import (
	"fmt"
	"strings"

	"abrams-fc/internal/model"
)

func MaturityTable(spec model.GradeSpec) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Age development for %s\n", spec.Label)
	b.WriteString(Rule())
	b.WriteString("\n")
	for _, p := range model.MaturityCurve(spec) {
		fmt.Fprintf(&b, "%-6.0f d   factor %s\n", p.AgeDays, FormatFactor(p.Factor))
	}
	return b.String()
}

func StrengthCurveTable(spec model.GradeSpec, kind model.ModelKind, waterCement float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Strength development for %s (%s, w/c %s)\n",
		spec.Label, kind, FormatRatio(waterCement))
	b.WriteString(Rule())
	b.WriteString("\n")
	for _, p := range model.StrengthCurve(spec, kind, waterCement) {
		fmt.Fprintf(&b, "%-6.0f d   %s\n", p.AgeDays, FormatMPa(p.Factor))
	}
	return b.String()
}
