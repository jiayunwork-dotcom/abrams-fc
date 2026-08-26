package input

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validSpec() Spec {
	return Spec{
		WaterCement: 0.5,
		CementGrade: "32.5",
		AgeDays:     28,
		DesignGrade: 30,
		Model:       "abrams",
	}
}

func TestValidateAcceptsWellFormedSpec(t *testing.T) {
	if err := Validate(validSpec()); err != nil {
		t.Fatalf("well-formed spec must validate, got %v", err)
	}
}

func TestValidateRejectsZeroWaterCement(t *testing.T) {
	s := validSpec()
	s.WaterCement = 0
	err := Validate(s)
	if err == nil {
		t.Fatal("expected an error for w/c = 0")
	}
	if !strings.Contains(err.Error(), "waterCementRatio") {
		t.Errorf("error %q should name the waterCementRatio field", err)
	}
}

func TestValidateRejectsNegativeWaterCement(t *testing.T) {
	s := validSpec()
	s.WaterCement = -0.3
	if err := Validate(s); err == nil {
		t.Fatal("expected an error for a negative w/c")
	}
}

func TestValidateRejectsExcessiveWaterCement(t *testing.T) {
	s := validSpec()
	s.WaterCement = 1.5
	if err := Validate(s); err == nil {
		t.Fatal("expected an error for w/c above 1.2")
	}
}

func TestValidateRejectsNonPositiveAge(t *testing.T) {
	s := validSpec()
	s.AgeDays = 0
	if err := Validate(s); err == nil {
		t.Fatal("expected an error for age = 0")
	}
	s.AgeDays = -3
	if err := Validate(s); err == nil {
		t.Fatal("expected an error for a negative age")
	}
}

func TestValidateRejectsEmptyCementGrade(t *testing.T) {
	s := validSpec()
	s.CementGrade = ""
	if err := Validate(s); err == nil {
		t.Fatal("expected an error for an empty cement grade")
	}
	s.CementGrade = "   "
	if err := Validate(s); err == nil {
		t.Fatal("expected an error for a blank cement grade")
	}
}

func TestValidateRejectsUnknownCementGrade(t *testing.T) {
	s := validSpec()
	s.CementGrade = "99.9"
	if err := Validate(s); err == nil {
		t.Fatal("expected an error for an unsupported cement grade")
	}
}

func TestValidateRejectsUnknownModel(t *testing.T) {
	s := validSpec()
	s.Model = "weibull"
	if err := Validate(s); err == nil {
		t.Fatal("expected an error for an unknown model")
	}
}

func TestWithDefaultsFillsMissingFields(t *testing.T) {
	s := WithDefaults(Spec{WaterCement: 0.5, CementGrade: "32.5", AgeDays: 7})
	if s.DesignGrade != 30 {
		t.Errorf("default design grade = %v, expected 30", s.DesignGrade)
	}
	if s.Model != "abrams" {
		t.Errorf("default model = %q, expected abrams", s.Model)
	}
}

func TestPrepareAcceptsMinimalScenario(t *testing.T) {
	s, err := Prepare(Spec{WaterCement: 0.5, CementGrade: "32.5", AgeDays: 28})
	if err != nil {
		t.Fatalf("minimal scenario must prepare, got %v", err)
	}
	if s.DesignGrade != 30 {
		t.Errorf("design grade = %v, expected default 30", s.DesignGrade)
	}
}

func TestParseRejectsBrokenJSON(t *testing.T) {
	if _, err := Parse([]byte(`{"waterCementRatio":`)); err == nil {
		t.Fatal("expected an error for truncated JSON")
	}
}

func TestToKernelResolvesValidatedSpec(t *testing.T) {
	s := validSpec()
	gs, kind, err := ToKernel(s)
	if err != nil {
		t.Fatalf("ToKernel failed: %v", err)
	}
	if gs.Grade == "" {
		t.Error("ToKernel must return a calibrated grade spec")
	}
	if kind != "abrams" {
		t.Errorf("model = %q, expected abrams", kind)
	}
}

func TestLoadExampleFile(t *testing.T) {
	s, err := LoadFile("../../example/c30-0p5.json")
	if err != nil {
		t.Fatalf("load example: %v", err)
	}
	if s.WaterCement != 0.5 {
		t.Errorf("waterCementRatio = %v, expected 0.5", s.WaterCement)
	}
	if s.CementGrade != "32.5" {
		t.Errorf("cementGrade = %q, expected 32.5", s.CementGrade)
	}
	if s.AgeDays != 28 {
		t.Errorf("ageDays = %v, expected 28", s.AgeDays)
	}
}

func TestLoadManyKeepsPerFileErrors(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.json")
	bad := filepath.Join(dir, "bad.json")
	content := `{"waterCementRatio": 0.5, "cementGrade": "32.5", "ageDays": 28}`
	if err := os.WriteFile(good, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte(`{"waterCementRatio": 0}`), 0o644); err != nil {
		t.Fatal(err)
	}
	specs, errs := LoadMany(good, bad, "missing.json")
	if len(specs) != 1 {
		t.Errorf("loaded %d specs, expected 1", len(specs))
	}
	if len(errs) != 2 {
		t.Errorf("got %d errors, expected 2", len(errs))
	}
}

func TestDescribeManySummarizes(t *testing.T) {
	out := DescribeMany("../../example/c30-0p5.json")
	if !strings.Contains(out, "32.5") || !strings.Contains(out, "0.50") {
		t.Errorf("description must contain the grade and the ratio:\n%s", out)
	}
	if !strings.Contains(out, "1 loaded, 0 failed") {
		t.Errorf("description must report the load summary:\n%s", out)
	}
}
