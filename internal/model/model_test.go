package model

import (
	"math"
	"strings"
	"testing"
)

func TestAbramsDecreasesWithWaterCement(t *testing.T) {
	gs, ok := LookupGrade(Grade325)
	if !ok {
		t.Fatal("grade 32.5 must be calibrated")
	}
	lo := Abrams28(gs, 0.4)
	hi := Abrams28(gs, 0.6)
	if hi >= lo {
		t.Errorf("strength at w/c=0.6 = %.3f, expected below w/c=0.4 = %.3f", hi, lo)
	}
}

func TestBolomeyDecreasesWithWaterCement(t *testing.T) {
	gs, _ := LookupGrade(Grade325)
	lo := Bolomey28(gs, 0.4)
	hi := Bolomey28(gs, 0.6)
	if hi >= lo {
		t.Errorf("Bolomey strength at w/c=0.6 = %.3f, expected below w/c=0.4 = %.3f", hi, lo)
	}
}

func TestMaturitySevenDaysBelowTwentyEight(t *testing.T) {
	for _, g := range KnownGrades() {
		gs, _ := LookupGrade(g)
		f7 := MaturityFactor(gs, SevenDays)
		f28 := MaturityFactor(gs, ReferenceAgeDays)
		if f7 >= f28 {
			t.Errorf("grade %s: factor at 7 d = %.4f, expected below 28 d = %.4f", g, f7, f28)
		}
	}
}

func TestMaturityFactorAtTwentyEightDaysIsOne(t *testing.T) {
	for _, g := range KnownGrades() {
		gs, _ := LookupGrade(g)
		f := MaturityFactor(gs, ReferenceAgeDays)
		if math.Abs(f-1) > 1e-9 {
			t.Errorf("grade %s: factor at 28 d = %.10f, expected exactly 1", g, f)
		}
	}
}

func TestGradeUpRaisesStrength(t *testing.T) {
	g325, _ := LookupGrade(Grade325)
	g525, _ := LookupGrade(Grade525)
	lo := Abrams28(g325, 0.5)
	hi := Abrams28(g525, 0.5)
	if hi <= lo {
		t.Errorf("grade 52.5 strength = %.3f, expected above grade 32.5 = %.3f at the same w/c", hi, lo)
	}
}

func TestCrossRulesHold(t *testing.T) {
	base, _ := LookupGrade(Grade325)
	if StrengthAt(base, ModelAbrams, 0.6) >= StrengthAt(base, ModelAbrams, 0.4) {
		t.Error("cross rule 1: raising w/c from 0.4 to 0.6 must lower the strength")
	}
	f7 := MaturityFactor(base, SevenDays)
	if MaturityFactor(base, ReferenceAgeDays) <= f7 {
		t.Error("cross rule 2: raising the age from 7 d to 28 d must raise the strength")
	}
	strong, _ := LookupGrade(Grade525)
	if StrengthAt(strong, ModelAbrams, 0.5) <= StrengthAt(base, ModelAbrams, 0.5) {
		t.Error("cross rule 3: raising the grade from 32.5 to 52.5 must raise the strength at a fixed w/c")
	}
}

func TestAbramsUsesExponentNotProduct(t *testing.T) {
	gs, _ := LookupGrade(Grade325)
	f04 := Abrams28(gs, 0.4)
	f08 := Abrams28(gs, 0.8)
	ratio := f08 / f04
	if ratio <= 0.6 || ratio >= 0.99 {
		t.Errorf("strength ratio f(0.8)/f(0.4) = %.4f, expected a non-linear value in (0.6, 0.99)", ratio)
	}
}

func TestComputeReportsDesignGrade(t *testing.T) {
	gs, _ := LookupGrade(Grade325)
	res := Compute(gs, ModelAbrams, 0.5, ReferenceAgeDays, 30)
	want := Abrams28(gs, 0.5)
	if math.Abs(res.F28-want) > 1e-9 {
		t.Errorf("F28 = %.6f, expected %.6f", res.F28, want)
	}
	if math.Abs(res.AgeFactor-1) > 1e-9 {
		t.Errorf("age factor at 28 d = %.10f, expected 1", res.AgeFactor)
	}
	if math.Abs(res.Fc-res.F28) > 1e-9 {
		t.Errorf("Fc = %.6f, expected F28 = %.6f at the reference age", res.Fc, res.F28)
	}
	if !res.Meets {
		t.Errorf("C30 design at w/c=0.5, 28 d must meet the grade, f_c = %.3f", res.Fc)
	}
}

func TestMaturityCurveMonotonic(t *testing.T) {
	gs, _ := LookupGrade(Grade425)
	pts := MaturityCurve(gs)
	if len(pts) != len(DefaultAges) {
		t.Fatalf("curve has %d points, expected %d", len(pts), len(DefaultAges))
	}
	for i := 1; i < len(pts); i++ {
		if pts[i].Factor <= pts[i-1].Factor {
			t.Errorf("age development not monotonic at index %d: %v then %v", i, pts[i-1], pts[i])
		}
	}
}

func TestSensitivityNegativeAcrossDomain(t *testing.T) {
	for _, g := range KnownGrades() {
		gs, _ := LookupGrade(g)
		for _, kind := range []ModelKind{ModelAbrams, ModelBolomey} {
			for _, wc := range []float64{0.3, 0.5, 0.7, 1.0} {
				d := StrengthSensitivity(gs, kind, wc, 1e-4)
				if d >= 0 {
					t.Errorf("grade %s %s: derivative at w/c=%v is %.6f, expected negative", g, kind, wc, d)
				}
			}
		}
	}
}

func TestMonotoneGridHolds(t *testing.T) {
	for _, g := range KnownGrades() {
		gs, _ := LookupGrade(g)
		if !MonotoneInWaterCement(gs, ModelAbrams, 40) {
			t.Errorf("grade %s: Abrams strength must decrease across the w/c grid", g)
		}
		if !MonotoneInWaterCement(gs, ModelBolomey, 40) {
			t.Errorf("grade %s: Bolomey strength must decrease across the w/c grid", g)
		}
		if !MonotoneInAge(gs) {
			t.Errorf("grade %s: maturity factor must increase across the age grid", g)
		}
	}
}

func TestSolveWaterCementRecoversInput(t *testing.T) {
	for _, g := range KnownGrades() {
		gs, _ := LookupGrade(g)
		for _, kind := range []ModelKind{ModelAbrams, ModelBolomey} {
			for _, wc := range []float64{0.4, 0.5, 0.6, 0.7} {
				target := StrengthAt(gs, kind, wc)
				got, err := SolveWaterCement(gs, kind, target)
				if err != nil {
					t.Errorf("grade %s %s: solve at w/c=%v failed: %v", g, kind, wc, err)
					continue
				}
				if math.Abs(got-wc) > 1e-6 {
					t.Errorf("grade %s %s: solved w/c = %.9f, expected %.9f", g, kind, got, wc)
				}
			}
		}
	}
}

func TestSolveAnalyticMatchesBisection(t *testing.T) {
	gs, _ := LookupGrade(Grade425)
	for _, kind := range []ModelKind{ModelAbrams, ModelBolomey} {
		for _, target := range []float64{35, 40, 45} {
			bis, errB := SolveWaterCement(gs, kind, target)
			if errB != nil {
				t.Errorf("%s: bisection failed for target %v: %v", kind, target, errB)
				continue
			}
			ana, errA := SolveWaterCementAnalytic(gs, kind, target)
			if errA != nil {
				t.Errorf("%s: analytic solve failed for target %v: %v", kind, target, errA)
				continue
			}
			if math.Abs(bis-ana) > 1e-6 {
				t.Errorf("%s: bisection %.9f vs analytic %.9f for target %v", kind, bis, ana, target)
			}
		}
	}
}

func TestSolveRejectsUnreachableTarget(t *testing.T) {
	gs, _ := LookupGrade(Grade325)
	if _, err := SolveWaterCement(gs, ModelAbrams, gs.AbramsA+10); err == nil {
		t.Error("expected an error for a target above the Abrams ceiling")
	}
	if _, err := SolveWaterCement(gs, ModelAbrams, 1); err == nil {
		t.Error("expected an error for a target below the reachable floor")
	}
	if _, err := SolveWaterCement(gs, ModelAbrams, -5); err == nil {
		t.Error("expected an error for a negative target")
	}
}

func TestCrossChecksAllPass(t *testing.T) {
	for _, g := range KnownGrades() {
		gs, _ := LookupGrade(g)
		for _, kind := range []ModelKind{ModelAbrams, ModelBolomey} {
			for _, c := range CrossChecks(gs, kind) {
				if !c.OK {
					t.Errorf("grade %s %s: cross check %q failed", g, kind, c.Name)
				}
			}
		}
	}
}

func TestParseGradeToleratesLabels(t *testing.T) {
	cases := []struct {
		raw  string
		want CementGrade
	}{
		{"32.5", Grade325},
		{" 42.5 ", Grade425},
		{"P.O 52.5", Grade525},
		{"32.5R", Grade325},
	}
	for _, c := range cases {
		got, err := ParseGrade(c.raw)
		if err != nil {
			t.Errorf("ParseGrade(%q) failed: %v", c.raw, err)
			continue
		}
		if got != c.want {
			t.Errorf("ParseGrade(%q) = %s, expected %s", c.raw, got, c.want)
		}
	}
}

func TestParseGradeRejectsEmptyAndUnknown(t *testing.T) {
	if _, err := ParseGrade(""); err == nil {
		t.Error("expected an error for an empty grade")
	}
	if _, err := ParseGrade("99.9"); err == nil {
		t.Error("expected an error for an unsupported grade")
	}
}

func TestResolveModelNames(t *testing.T) {
	for _, name := range []string{"", "abrams", "ABRAMS", "bolomey", "Bolo"} {
		if _, ok := ResolveModel(name); !ok {
			t.Errorf("model name %q must resolve", name)
		}
	}
	if _, ok := ResolveModel("weibull"); ok {
		t.Error("unsupported model name must not resolve")
	}
}

func TestClassifyStrengthMapsStandardClasses(t *testing.T) {
	reached, next := ClassifyStrength(34.9)
	if reached != 30 {
		t.Errorf("class reached = %v, expected 30", reached)
	}
	if next != 35 {
		t.Errorf("next class = %v, expected 35", next)
	}
	reached, next = ClassifyStrength(18)
	if reached != 0 || next != 20 {
		t.Errorf("below C20: reached=%v next=%v, expected 0 and 20", reached, next)
	}
	reached, next = ClassifyStrength(61)
	if reached != 60 || next != 0 {
		t.Errorf("above C60: reached=%v next=%v, expected 60 and 0", reached, next)
	}
}

func TestStrengthDropIsPositiveAcrossIntervals(t *testing.T) {
	for _, g := range KnownGrades() {
		gs, _ := LookupGrade(g)
		for _, kind := range []ModelKind{ModelAbrams, ModelBolomey} {
			for _, s := range RatioMatrix(gs, kind) {
				if s.Drop <= 0 {
					t.Errorf("grade %s %s: drop over w/c %.1f->%.1f = %.2f%%, expected positive",
						g, kind, s.From, s.To, s.Drop)
				}
			}
		}
	}
}

func TestGradeBoostPositive(t *testing.T) {
	boost := GradeBoost(Grade325, Grade525, ModelAbrams, 0.5)
	if boost <= 0 {
		t.Errorf("grade boost = %.2f%%, expected positive", boost)
	}
}

func TestMaturityGainPositive(t *testing.T) {
	for _, g := range KnownGrades() {
		gs, _ := LookupGrade(g)
		if gain := MaturityGain(gs); gain <= 0 {
			t.Errorf("grade %s: maturity gain = %.2f%%, expected positive", g, gain)
		}
	}
}

func TestAgeForFactorInvertsMaturity(t *testing.T) {
	for _, g := range KnownGrades() {
		gs, _ := LookupGrade(g)
		for _, r := range []float64{0.5, 0.7, 0.9} {
			age, err := AgeForFactor(gs, r)
			if err != nil {
				t.Errorf("grade %s: AgeForFactor(%v) failed: %v", g, r, err)
				continue
			}
			got := MaturityFactor(gs, age)
			if math.Abs(got-r) > 1e-6 {
				t.Errorf("grade %s: factor at solved age = %.9f, expected %.9f", g, got, r)
			}
		}
	}
}

func TestAgeForStrengthRejectsUnreachable(t *testing.T) {
	gs, _ := LookupGrade(Grade325)
	f28 := StrengthAt(gs, ModelAbrams, 0.5)
	if _, err := AgeForStrength(gs, f28, f28+1); err == nil {
		t.Error("expected an error for a target above f_28")
	}
	if _, err := AgeForStrength(gs, f28, -1); err == nil {
		t.Error("expected an error for a negative target")
	}
}

func TestReachableRangeContainsStrength(t *testing.T) {
	gs, _ := LookupGrade(Grade325)
	for _, kind := range []ModelKind{ModelAbrams, ModelBolomey} {
		r := ReachableRange(gs, kind)
		fc := StrengthAt(gs, kind, 0.5)
		if !r.Contains(fc) {
			t.Errorf("%s: range %v does not contain strength at w/c=0.5 = %v", kind, r, fc)
		}
		if r.Contains(r.Min - 1) {
			t.Errorf("%s: range must not contain values below its minimum", kind)
		}
	}
}

func TestDescribeGradeListsCalibration(t *testing.T) {
	desc, err := DescribeGrade(Grade425)
	if err != nil {
		t.Fatalf("DescribeGrade failed: %v", err)
	}
	if !strings.Contains(desc, "42.5") || !strings.Contains(desc, "Abrams") || !strings.Contains(desc, "Bolomey") {
		t.Errorf("description %q must name the class and both laws", desc)
	}
}

func TestMaturityMilestonesIncreasing(t *testing.T) {
	gs, _ := LookupGrade(Grade325)
	ms, err := MaturityAgeGrid(gs)
	if err != nil {
		t.Fatalf("MaturityAgeGrid failed: %v", err)
	}
	for i := 1; i < len(ms); i++ {
		if ms[i].AgeDays <= ms[i-1].AgeDays {
			t.Errorf("milestones not increasing between %v and %v", ms[i-1], ms[i])
		}
	}
}

func TestClassifyWaterCementBands(t *testing.T) {
	cases := []struct {
		wc   float64
		want WaterCementBand
	}{
		{0.40, BandDense},
		{0.45, BandDense},
		{0.50, BandNormal},
		{0.60, BandNormal},
		{0.70, BandLean},
	}
	for _, c := range cases {
		if got := ClassifyWaterCement(c.wc); got != c.want {
			t.Errorf("ClassifyWaterCement(%v) = %s, expected %s", c.wc, got, c.want)
		}
	}
}

func TestFeretDecreasesWithWaterCement(t *testing.T) {
	gs, _ := LookupGrade(Grade325)
	lo := Feret28(gs, 0.4)
	hi := Feret28(gs, 0.6)
	if hi >= lo {
		t.Errorf("Feret strength at w/c=0.6 = %.3f, expected below w/c=0.4 = %.3f", hi, lo)
	}
}

func TestFeretAnalyticMatchesBisection(t *testing.T) {
	gs, _ := LookupGrade(Grade425)
	target := Feret28(gs, 0.52)
	analytic, err := SolveWaterCementAnalytic(gs, ModelFeret, target)
	if err != nil {
		t.Fatal(err)
	}
	numeric, err := SolveWaterCement(gs, ModelFeret, target)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(analytic-numeric) > 1e-6 {
		t.Errorf("feret analytic w/c %.8f vs bisection %.8f", analytic, numeric)
	}
	if math.Abs(analytic-0.52) > 1e-6 {
		t.Errorf("feret inverse recovered %.8f, expected 0.52", analytic)
	}
}

func TestRaisingAirLowersFeret(t *testing.T) {
	gs, _ := LookupGrade(Grade425)
	ok, err := RaisingAirLowersFeret(gs, 0.5, 0.01, 0.04)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("raising air fraction must lower Feret strength")
	}
}

func TestCharacteristicIsBelowMean(t *testing.T) {
	fck, err := MeanToCharacteristic(38, DefaultStdDevMPa)
	if err != nil {
		t.Fatal(err)
	}
	if fck >= 38 {
		t.Fatalf("fck %v must lie below the mean", fck)
	}
	want := 38 - FractileK5*DefaultStdDevMPa
	if math.Abs(fck-want) > 1e-12 {
		t.Fatalf("fck %v want %v", fck, want)
	}
}

func TestMeetsDesignButNotCharacteristic(t *testing.T) {
	gs, _ := LookupGrade(Grade325)
	res := Compute(gs, ModelAbrams, 0.55, 28, 30)
	if !res.Meets {
		t.Fatalf("mean f_c %v should still meet design 30", res.Fc)
	}
	ok, err := MeetsCharacteristic(res.Fc, 30, ReadyMixStdDevMPa)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatalf("with sigma=5, f_c %v should fail fck=30", res.Fc)
	}
}

func TestSampleCharacteristicRoundTrip(t *testing.T) {
	values := []float64{34.0, 36.0, 35.0, 37.0}
	fck, err := CharacteristicFromSamples(values)
	if err != nil {
		t.Fatal(err)
	}
	mean, err := SampleMean(values)
	if err != nil {
		t.Fatal(err)
	}
	if fck >= mean {
		t.Fatalf("sample fck %v must be below mean %v", fck, mean)
	}
}
