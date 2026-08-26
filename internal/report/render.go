package report

import (
	"fmt"
	"strings"

	"abrams-fc/internal/model"
)

func Render(r model.Result) string {
	var b strings.Builder
	b.WriteString(Heading(r.Model))
	b.WriteString("\n")
	b.WriteString(Rule())
	b.WriteString("\n")
	fmt.Fprintf(&b, "%-14s: %s\n", "cement grade", r.Spec.Label)
	fmt.Fprintf(&b, "%-14s: %s\n", "model", r.Model)
	fmt.Fprintf(&b, "%-14s: %s\n", "w/c", FormatRatio(r.WaterCement))
	fmt.Fprintf(&b, "%-14s: %s\n", "age", FormatDays(r.AgeDays))
	fmt.Fprintf(&b, "%-14s: %s\n", "age factor", FormatFactor(r.AgeFactor))
	fmt.Fprintf(&b, "%-14s: %s\n", "f_c28", FormatMPa(r.F28))
	fmt.Fprintf(&b, "%-14s: %s\n", "f_c(t)", FormatMPa(r.Fc))
	fmt.Fprintf(&b, "%-14s: %s\n", "design grade", FormatGrade(r.DesignGrade))
	fmt.Fprintf(&b, "%-14s: %s\n", "result", Verdict(r))
	return b.String()
}
