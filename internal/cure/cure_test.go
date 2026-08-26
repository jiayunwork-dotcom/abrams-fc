package cure

import (
	"math"
	"testing"

	"abrams-fc/internal/model"
)

func TestEquivalentAgeMatchesCalendarAtReference(t *testing.T) {
	hist := AtReference(7)
	te, err := EquivalentAge(hist)
	if err != nil {
		t.Fatal(err)
	}
	cal, err := CalendarAge(hist)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(te-cal) > 1e-12 {
		t.Fatalf("at Tref equivalent age %v calendar %v", te, cal)
	}
}

func TestHotterCureRaisesFcAtFixedCalendarAge(t *testing.T) {
	gs, ok := model.LookupGrade(model.Grade425)
	if !ok {
		t.Fatal("grade 42.5")
	}
	calDays := 7.0
	refHist := AtReference(calDays)
	hotHist := HotterThan(calDays, 20)
	refRes, refCal, err := ComputeWithHistory(gs, model.ModelAbrams, 0.5, 30, refHist)
	if err != nil {
		t.Fatal(err)
	}
	hotRes, hotCal, err := ComputeWithHistory(gs, model.ModelAbrams, 0.5, 30, hotHist)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(refCal-calDays) > 1e-12 || math.Abs(hotCal-calDays) > 1e-12 {
		t.Fatalf("calendar ages drifted: ref %v hot %v", refCal, hotCal)
	}
	calendar := model.Compute(gs, model.ModelAbrams, 0.5, calDays, 30)
	if math.Abs(refRes.Fc-calendar.Fc) > 1e-9 {
		t.Fatalf("reference history must match calendar Compute: %v vs %v", refRes.Fc, calendar.Fc)
	}
	if hotRes.Fc <= refRes.Fc {
		t.Fatalf("hotter cure f_c %v must exceed reference %v at the same calendar age", hotRes.Fc, refRes.Fc)
	}
	if hotRes.AgeDays <= calendar.AgeDays {
		t.Fatalf("equivalent age %v must exceed calendar %v", hotRes.AgeDays, calendar.AgeDays)
	}
}

func TestRejectsTemperatureAtOrBelowDatum(t *testing.T) {
	_, err := EquivalentAge([]Interval{{TempC: DatumC, Days: 3}})
	if err == nil {
		t.Fatal("temperature at datum must be rejected")
	}
	_, err = EquivalentAge([]Interval{{TempC: DatumC - 5, Days: 3}})
	if err == nil {
		t.Fatal("temperature below datum must be rejected")
	}
}

func TestRejectsNonPositiveDuration(t *testing.T) {
	if _, err := CalendarAge([]Interval{{TempC: 20, Days: 0}}); err == nil {
		t.Fatal("zero duration must be rejected")
	}
	if _, err := EquivalentAge(nil); err == nil {
		t.Fatal("empty history must be rejected")
	}
}

func TestSegmentedHistorySumsCalendar(t *testing.T) {
	hist := []Interval{
		{TempC: 20, Days: 2},
		{TempC: 30, Days: 5},
	}
	cal, err := CalendarAge(hist)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(cal-7) > 1e-12 {
		t.Fatalf("calendar age %v, expected 7", cal)
	}
	te, err := EquivalentAge(hist)
	if err != nil {
		t.Fatal(err)
	}
	want := ((20-DatumC)*2 + (30-DatumC)*5) / (ReferenceC - DatumC)
	if math.Abs(te-want) > 1e-12 {
		t.Fatalf("equivalent age %v want %v", te, want)
	}
}
