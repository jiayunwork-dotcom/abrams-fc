package report

import (
	"fmt"
	"strings"

	"abrams-fc/internal/model"
)

// DropTable renders the strength loss in percent over the standard
// water-cement intervals for one grade and model. The numbers quantify
// the cross rule "w/c up, strength down" and expose how steeply the
// strength erodes as the mix gets wetter.
func DropTable(spec model.GradeSpec, kind model.ModelKind) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Strength loss over w/c intervals (%s)\n", kind)
	b.WriteString(Rule())
	b.WriteString("\n")
	for _, s := range model.RatioMatrix(spec, kind) {
		fmt.Fprintf(&b, "w/c %s -> %s   loss %s\n",
			FormatRatio(s.From), FormatRatio(s.To), FormatPercent(s.Drop))
	}
	return b.String()
}

// GradeBoostLine renders the strength gain when the cement class moves
// from 32.5 to 52.5 at a fixed water-cement ratio.
func GradeBoostLine(kind model.ModelKind, wc float64) string {
	boost := model.GradeBoost(model.Grade325, model.Grade525, kind, wc)
	return fmt.Sprintf("grade 32.5 -> 52.5 at w/c %s: +%s\n",
		FormatRatio(wc), FormatPercent(boost))
}

// MaturityGainLine renders the strength gain when the age moves from 7
// days to 28 days for the given cement class.
func MaturityGainLine(spec model.GradeSpec) string {
	gain := model.MaturityGain(spec)
	return fmt.Sprintf("age 7 d -> 28 d for %s: +%s\n",
		spec.Label, FormatPercent(gain))
}

// MilestoneTable renders the ages at which the maturity factor reaches
// the standard milestones.
func MilestoneTable(spec model.GradeSpec) string {
	ms, err := model.MaturityAgeGrid(spec)
	var b strings.Builder
	fmt.Fprintf(&b, "Maturity milestones for %s\n", spec.Label)
	b.WriteString(Rule())
	b.WriteString("\n")
	if err != nil {
		fmt.Fprintf(&b, "unreachable: %v\n", err)
		return b.String()
	}
	for _, m := range ms {
		fmt.Fprintf(&b, "%-4.0f%% of f_28 at %s\n", m.Ratio*100, FormatDays(m.AgeDays))
	}
	return b.String()
}
