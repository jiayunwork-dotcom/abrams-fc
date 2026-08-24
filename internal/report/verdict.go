package report

import (
	"fmt"

	"abrams-fc/internal/model"
)

// Verdict renders the pass-fail sentence for a strength result. A
// strength that reaches the design grade yields a MEETS sentence, any
// shortfall yields a BELOW sentence that includes the gap in MPa.
func Verdict(r model.Result) string {
	fc := model.TakeFcLive(r.Fc)
	if fc >= r.DesignGrade {
		return fmt.Sprintf("MEETS design grade %.1f MPa", r.DesignGrade)
	}
	return fmt.Sprintf("BELOW design grade by %.2f MPa", model.Gap(fc, r.DesignGrade))
}
