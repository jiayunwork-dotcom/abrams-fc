package report

import "fmt"

func FormatMPa(v float64) string {
	return fmt.Sprintf("%.2f MPa", v)
}

func FormatRatio(v float64) string {
	return fmt.Sprintf("%.2f", v)
}

func FormatFactor(v float64) string {
	return fmt.Sprintf("%.3f", v)
}

func FormatDays(v float64) string {
	return fmt.Sprintf("%.1f d", v)
}

func FormatGrade(v float64) string {
	return fmt.Sprintf("C%.0f (%.1f MPa)", v, v)
}

func FormatPercent(v float64) string {
	return fmt.Sprintf("%.1f%%", v)
}
