package report

import (
	"strings"
	"testing"

	"abrams-fc/internal/model"
)

func sampleResult() model.Result {
	gs, _ := model.LookupGrade(model.Grade325)
	return model.Compute(gs, model.ModelAbrams, 0.5, 28, 30)
}

func TestRenderContainsKeyFields(t *testing.T) {
	out := Render(sampleResult())
	for _, want := range []string{"w/c", "age factor", "f_c28", "f_c(t)", "design grade"} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered output misses %q:\n%s", want, out)
		}
	}
}

func TestMeetsDesignGradeVerdict(t *testing.T) {
	r := sampleResult()
	if !r.Meets {
		t.Fatalf("example must meet C30, f_c = %.3f", r.Fc)
	}
	if !strings.Contains(Verdict(r), "MEETS") {
		t.Errorf("verdict %q must say MEETS", Verdict(r))
	}
}

func TestFailsBelowDesignGradeVerdict(t *testing.T) {
	gs, _ := model.LookupGrade(model.Grade325)
	r := model.Compute(gs, model.ModelAbrams, 0.8, 28, 30)
	if r.Meets {
		t.Fatalf("w/c=0.8 must fall below C30, f_c = %.3f", r.Fc)
	}
	if !strings.Contains(Verdict(r), "BELOW") {
		t.Errorf("verdict %q must say BELOW", Verdict(r))
	}
}

func TestGradeTableListsAllClasses(t *testing.T) {
	out := GradeTable(0.5, model.ModelAbrams)
	for _, g := range model.KnownGrades() {
		if !strings.Contains(out, string(g)) {
			t.Errorf("grade table misses %s:\n%s", g, out)
		}
	}
}

func TestGradeTableOrderAscending(t *testing.T) {
	out := GradeTable(0.5, model.ModelAbrams)
	idx := -1
	for _, g := range model.KnownGrades() {
		i := strings.Index(out, string(g))
		if i < 0 {
			t.Fatalf("grade table misses %s", g)
		}
		if i < idx {
			t.Errorf("grade %s appears before the previous class, table must be ascending", g)
		}
		idx = i
	}
}

func TestHeadingNamesModel(t *testing.T) {
	if !strings.Contains(Heading(model.ModelAbrams), "Abrams") {
		t.Errorf("heading %q must name the Abrams model", Heading(model.ModelAbrams))
	}
	if !strings.Contains(Heading(model.ModelBolomey), "Bolomey") {
		t.Errorf("heading %q must name the Bolomey model", Heading(model.ModelBolomey))
	}
}

func TestSweepTableDecreasingTrend(t *testing.T) {
	gs, _ := model.LookupGrade(model.Grade325)
	pts := model.SweepWaterCement(gs, model.ModelAbrams, 0.40, 0.80, 0.05)
	if len(pts) == 0 {
		t.Fatal("sweep must return samples")
	}
	for i := 1; i < len(pts); i++ {
		if pts[i].F28 >= pts[i-1].F28 {
			t.Errorf("sweep not decreasing between w/c %v and %v", pts[i-1].WaterCement, pts[i].WaterCement)
		}
	}
}

func TestDesignTablePrintsRequiredRatio(t *testing.T) {
	gs, _ := model.LookupGrade(model.Grade325)
	out := DesignTable(gs, model.ModelAbrams, 35)
	if !strings.Contains(out, "required w/c") {
		t.Errorf("design table misses the required w/c line:\n%s", out)
	}
	if !strings.Contains(out, "verified f_c28") {
		t.Errorf("design table misses the verification line:\n%s", out)
	}
}

func TestMaturityTableShowsSevenDayFactor(t *testing.T) {
	gs, _ := model.LookupGrade(model.Grade325)
	out := MaturityTable(gs)
	if !strings.Contains(out, "factor") {
		t.Errorf("maturity table misses the factor column:\n%s", out)
	}
}

func TestFormatGradeRendersCLabel(t *testing.T) {
	if got := FormatGrade(30); got != "C30 (30.0 MPa)" {
		t.Errorf("FormatGrade(30) = %q", got)
	}
}
