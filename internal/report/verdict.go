package report

import (
	"fmt"

	"abrams-fc/internal/model"
)

func Verdict(r model.Result) string {
	if r.Meets {
		return fmt.Sprintf("MEETS design grade %.1f MPa", r.DesignGrade)
	}
	return fmt.Sprintf("BELOW design grade by %.2f MPa", model.Gap(r.Fc, r.DesignGrade))
}
