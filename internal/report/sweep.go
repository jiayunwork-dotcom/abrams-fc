package report

import (
	"fmt"
	"strings"

	"abrams-fc/internal/model"
)

// SweepTable renders the 28-day strength of a cement class over the
// standard water-cement grid from 0.40 to 0.80. The decreasing trend
// of the column makes the cross rule "w/c up, strength down" visible
// in a single glance.
func SweepTable(spec model.GradeSpec, kind model.ModelKind) string {
	var b strings.Builder
	fmt.Fprintf(&b, "w/c sweep for %s (%s, 28 d)\n", spec.Label, kind)
	b.WriteString(Rule())
	b.WriteString("\n")
	for _, p := range model.SweepWaterCement(spec, kind, 0.40, 0.80, 0.05) {
		fmt.Fprintf(&b, "w/c %s   %s\n", FormatRatio(p.WaterCement), FormatMPa(p.F28))
	}
	return b.String()
}

// DesignTable renders the outcome of the inverse design problem: the
// water-cement ratio required to reach a target 28-day strength with
// the given cement class and model, followed by a verification line
// that re-evaluates the strength at the solved ratio.
func DesignTable(spec model.GradeSpec, kind model.ModelKind, target float64) string {
	wc, err := model.SolveWaterCement(spec, kind, target)
	var b strings.Builder
	fmt.Fprintf(&b, "Mix design for %s (target %s, %s)\n",
		spec.Label, FormatMPa(target), kind)
	b.WriteString(Rule())
	b.WriteString("\n")
	if err != nil {
		fmt.Fprintf(&b, "unreachable: %v\n", err)
		return b.String()
	}
	fmt.Fprintf(&b, "required w/c   : %s\n", FormatRatio(wc))
	fmt.Fprintf(&b, "verified f_c28 : %s\n", FormatMPa(model.StrengthAt(spec, kind, wc)))
	return b.String()
}
