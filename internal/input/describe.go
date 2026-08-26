package input

import (
	"fmt"
	"strings"
)

func Describe(s Spec) string {
	var b strings.Builder
	fmt.Fprintf(&b, "cement grade  : %s\n", s.CementGrade)
	fmt.Fprintf(&b, "w/c           : %.2f\n", s.WaterCement)
	fmt.Fprintf(&b, "age           : %.1f d\n", s.AgeDays)
	fmt.Fprintf(&b, "design grade  : %.1f MPa\n", s.DesignGrade)
	fmt.Fprintf(&b, "model         : %s\n", s.Model)
	return b.String()
}

func Fields() []string {
	return []string{"cementGrade", "waterCementRatio", "ageDays", "designGradeMpa", "model"}
}
