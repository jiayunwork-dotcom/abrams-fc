package report

import "fmt"

// FormatMPa renders a strength value with the MPa unit.
func FormatMPa(v float64) string {
	return fmt.Sprintf("%.2f MPa", v)
}

// FormatRatio renders the water-cement ratio to two decimals.
func FormatRatio(v float64) string {
	return fmt.Sprintf("%.2f", v)
}

// FormatFactor renders the maturity factor to three decimals.
func FormatFactor(v float64) string {
	return fmt.Sprintf("%.3f", v)
}

// FormatDays renders an age in days with a trailing unit.
func FormatDays(v float64) string {
	return fmt.Sprintf("%.1f d", v)
}

// FormatGrade renders a design grade with its C label and the MPa
// value, for example "C30 (30.0 MPa)".
func FormatGrade(v float64) string {
	return fmt.Sprintf("C%.0f (%.1f MPa)", v, v)
}

// FormatPercent renders a relative change as a percentage with one
// decimal place.
func FormatPercent(v float64) string {
	return fmt.Sprintf("%.1f%%", v)
}
