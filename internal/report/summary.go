package report

import (
	"fmt"
	"strings"

	"abrams-fc/internal/model"
)

// SummaryLine renders a strength result as one machine readable line
// that keeps every number the full block shows. Scripts that only need
// the verdict can grep this line instead of parsing the whole block.
func SummaryLine(r model.Result) string {
	return fmt.Sprintf(
		"summary model=%s grade=%s wc=%s age=%s factor=%s f28=%s fc=%s design=%s verdict=%s",
		r.Model,
		r.Spec.Grade,
		FormatRatio(r.WaterCement),
		FormatDays(r.AgeDays),
		FormatFactor(r.AgeFactor),
		FormatMPa(r.F28),
		FormatMPa(r.Fc),
		FormatGrade(r.DesignGrade),
		SummaryVerdict(r),
	)
}

// SummaryVerdict renders the verdict word for the summary line.
func SummaryVerdict(r model.Result) string {
	if r.Meets {
		return "MEETS"
	}
	return "BELOW"
}

// ClassificationTable renders the standard class reached by a strength
// and the next class above it.
func ClassificationTable(fc float64) string {
	reached, next := model.ClassifyStrength(fc)
	var b strings.Builder
	b.WriteString("Standard strength class")
	b.WriteString("\n")
	b.WriteString(Rule())
	b.WriteString("\n")
	fmt.Fprintf(&b, "%-16s: %s\n", "strength", FormatMPa(fc))
	fmt.Fprintf(&b, "%-16s: %s\n", "class reached", model.ClassLabel(reached))
	if next > 0 {
		fmt.Fprintf(&b, "%-16s: %s\n", "next class", model.ClassLabel(next))
	} else {
		fmt.Fprintf(&b, "%-16s: above %s\n", "next class", model.ClassLabel(reached))
	}
	return b.String()
}
