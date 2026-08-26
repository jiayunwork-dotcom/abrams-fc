package report

import (
	"fmt"
	"strings"

	"abrams-fc/internal/model"
)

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

func GradeBoostLine(kind model.ModelKind, wc float64) string {
	boost := model.GradeBoost(model.Grade325, model.Grade525, kind, wc)
	return fmt.Sprintf("grade 32.5 -> 52.5 at w/c %s: +%s\n",
		FormatRatio(wc), FormatPercent(boost))
}

func MaturityGainLine(spec model.GradeSpec) string {
	gain := model.MaturityGain(spec)
	return fmt.Sprintf("age 7 d -> 28 d for %s: +%s\n",
		spec.Label, FormatPercent(gain))
}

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
