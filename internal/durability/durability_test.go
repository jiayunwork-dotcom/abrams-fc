package durability

import (
	"testing"

	"abrams-fc/internal/model"
)

func TestExposureRejectsOverLimitWC(t *testing.T) {
	err := CheckMix(0.55, 320, XC4)
	if err == nil {
		t.Fatal("XC4 must reject w/c 0.55")
	}
	if err := CheckMix(0.50, 320, XC4); err != nil {
		t.Fatalf("XC4 must accept w/c 0.50: %v", err)
	}
}

func TestCombinedVerdictStrengthVsExposure(t *testing.T) {
	gs, ok := model.LookupGrade(model.Grade425)
	if !ok {
		t.Fatal("grade 42.5")
	}
	res := model.Compute(gs, model.ModelAbrams, 0.55, 28, 30)
	if !res.Meets {
		t.Fatalf("Abrams at w/c 0.55 for 42.5 must still meet C30, f_c=%v", res.Fc)
	}
	comb, err := Combine(res, 320, XC4)
	if err != nil {
		t.Fatal(err)
	}
	if !comb.StrengthMeets {
		t.Fatal("combined strength flag must follow Result.Meets")
	}
	if comb.ExposureOK {
		t.Fatal("XC4 must fail the mix even though C30 is met")
	}
	if comb.Accepts() {
		t.Fatal("Accepts must require both strength and exposure")
	}
	okMix := model.Compute(gs, model.ModelAbrams, 0.48, 28, 30)
	pass, err := Combine(okMix, 320, XC4)
	if err != nil {
		t.Fatal(err)
	}
	if !pass.Accepts() {
		t.Fatalf("w/c 0.48 and 320 kg/m3 should pass XC4+C30, reasons=%v", pass.Reasons)
	}
}

func TestParseClassAliases(t *testing.T) {
	c, err := ParseClass("xc-4")
	if err != nil {
		t.Fatal(err)
	}
	if c != XC4 {
		t.Fatalf("got %s", c)
	}
	if _, err := ParseClass(""); err == nil {
		t.Fatal("empty class must fail")
	}
	if _, err := ParseClass("XY9"); err == nil {
		t.Fatal("unknown class must fail")
	}
}

func TestTightestTakesLowestWC(t *testing.T) {
	lim, err := Tightest([]Class{XC1, XC4, XD1})
	if err != nil {
		t.Fatal(err)
	}
	if lim.MaxWC > 0.50+1e-12 {
		t.Fatalf("tightest max w/c %v, expected 0.50 from XC4", lim.MaxWC)
	}
	if lim.MinCement < 300 {
		t.Fatalf("tightest min cement %v", lim.MinCement)
	}
}

func TestCementBelowMinimumRejected(t *testing.T) {
	if err := CheckMix(0.45, 250, XC4); err == nil {
		t.Fatal("cement below 300 kg/m3 must fail XC4")
	}
}
