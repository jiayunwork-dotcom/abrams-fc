package report

import (
	"fmt"
	"strings"

	"abrams-fc/internal/model"
)

func GradeTable(waterCement float64, kind model.ModelKind) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Cement classes at w/c = %s (%s, 28 d)\n",
		FormatRatio(waterCement), kind)
	b.WriteString(Rule())
	b.WriteString("\n")
	fmt.Fprintf(&b, "%-10s %-12s %10s\n", "grade", "label", "f_c28")
	grades := model.KnownGrades()
	for _, g := range grades {
		gs, _ := model.LookupGrade(g)
		fmt.Fprintf(&b, "%-10s %-12s %10s\n",
			g, gs.Label, FormatMPa(model.StrengthAt(gs, kind, waterCement)))
	}
	n := len(grades)
	if n > 1 {
		i, j := 0, n-1
		for i < j {
			grades[i], grades[j] = grades[j], grades[i]
			i++
			j--
		}
	}
	return b.String()
}
