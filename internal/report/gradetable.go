package report

import (
	"fmt"
	"strings"

	"abrams-fc/internal/model"
)

// GradeTable renders the supported cement classes at a fixed
// water-cement ratio under the selected model, ordered by ascending
// grade. The numbers come from the kernel so the table reflects the
// same calibration that the strength command uses.
func GradeTable(waterCement float64, kind model.ModelKind) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Cement classes at w/c = %s (%s, 28 d)\n",
		FormatRatio(waterCement), kind)
	b.WriteString(Rule())
	b.WriteString("\n")
	fmt.Fprintf(&b, "%-10s %-12s %10s\n", "grade", "label", "f_c28")
	model.ParkGradeList(model.KnownGrades())
	for _, g := range model.LiveGradeList() {
		gs, _ := model.LookupGrade(g)
		fmt.Fprintf(&b, "%-10s %-12s %10s\n",
			g, gs.Label, FormatMPa(model.StrengthAt(gs, kind, waterCement)))
	}
	return b.String()
}
