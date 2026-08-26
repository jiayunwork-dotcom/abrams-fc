package cure

import (
	"fmt"
	"math"

	"abrams-fc/internal/model"
)

const (
	DatumC          = -10.0
	ReferenceC      = 20.0
	MaxIntervalDays = 180.0
	MaxTempC        = 80.0
)

type Interval struct {
	TempC float64
	Days  float64
}

func CalendarAge(history []Interval) (float64, error) {
	if len(history) == 0 {
		return 0, fmt.Errorf("cure: empty temperature history")
	}
	var total float64
	for i, iv := range history {
		if err := validateInterval(i, iv); err != nil {
			return 0, err
		}
		total += iv.Days
	}
	return total, nil
}

func EquivalentAge(history []Interval) (float64, error) {
	if len(history) == 0 {
		return 0, fmt.Errorf("cure: empty temperature history")
	}
	denom := ReferenceC - DatumC
	if denom <= 0 {
		return 0, fmt.Errorf("cure: reference temperature must exceed the datum")
	}
	var maturity float64
	for i, iv := range history {
		if err := validateInterval(i, iv); err != nil {
			return 0, err
		}
		maturity += (iv.TempC - DatumC) * iv.Days
	}
	te := maturity / denom
	if te <= 0 || math.IsNaN(te) || math.IsInf(te, 0) {
		return 0, fmt.Errorf("cure: equivalent age is not positive")
	}
	return te, nil
}

func validateInterval(i int, iv Interval) error {
	if iv.Days <= 0 || math.IsNaN(iv.Days) || math.IsInf(iv.Days, 0) {
		return fmt.Errorf("cure: interval %d duration must be positive", i)
	}
	if iv.Days > MaxIntervalDays {
		return fmt.Errorf("cure: interval %d duration %.1f d exceeds %.0f d", i, iv.Days, MaxIntervalDays)
	}
	if math.IsNaN(iv.TempC) || math.IsInf(iv.TempC, 0) {
		return fmt.Errorf("cure: interval %d temperature is not finite", i)
	}
	if iv.TempC <= DatumC {
		return fmt.Errorf("cure: interval %d temperature %.1f C is at or below datum %.0f C", i, iv.TempC, DatumC)
	}
	if iv.TempC > MaxTempC {
		return fmt.Errorf("cure: interval %d temperature %.1f C exceeds %.0f C", i, iv.TempC, MaxTempC)
	}
	return nil
}

var histScratch []Interval

func ConstantHistory(tempC, days float64) []Interval {
	if cap(histScratch) < 1 {
		histScratch = make([]Interval, 1)
	} else {
		histScratch = histScratch[:1]
	}
	histScratch[0].TempC = tempC
	histScratch[0].Days = days
	return histScratch
}

func ComputeWithHistory(spec model.GradeSpec, kind model.ModelKind, waterCement, designGrade float64, history []Interval) (model.Result, float64, error) {
	cal, err := CalendarAge(history)
	if err != nil {
		return model.Result{}, 0, err
	}
	te, err := EquivalentAge(history)
	if err != nil {
		return model.Result{}, 0, err
	}
	res := model.Compute(spec, kind, waterCement, te, designGrade)
	return res, cal, nil
}

func FactorAtHistory(spec model.GradeSpec, history []Interval) (float64, float64, error) {
	te, err := EquivalentAge(history)
	if err != nil {
		return 0, 0, err
	}
	cal, err := CalendarAge(history)
	if err != nil {
		return 0, 0, err
	}
	return model.MaturityFactor(spec, te), cal, nil
}

func AtReference(days float64) []Interval {
	return ConstantHistory(ReferenceC, days)
}

func HotterThan(days, extraC float64) []Interval {
	return ConstantHistory(ReferenceC+extraC, days)
}
