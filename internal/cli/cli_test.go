package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStrengthCommandReadsExample(t *testing.T) {
	var out, errb bytes.Buffer
	code := Main([]string{"strength", "../../example/c30-0p5.json"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "MEETS") {
		t.Errorf("expected a MEETS verdict in the output:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "MPa") {
		t.Errorf("expected MPa values in the output:\n%s", out.String())
	}
}

func TestStrengthCommandSevenDaysBelowDesignGrade(t *testing.T) {
	var out, errb bytes.Buffer
	code := Main([]string{"strength", "../../example/c30-7d.json"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "BELOW") {
		t.Errorf("7-day strength must be reported as BELOW the C30 grade:\n%s", out.String())
	}
}

func TestStrengthCommandBolomeyModel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bolo.json")
	content := `{"waterCementRatio": 0.5, "cementGrade": "32.5", "ageDays": 28, "designGradeMpa": 30, "model": "bolomey"}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	code := Main([]string{"strength", path}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "Bolomey") {
		t.Errorf("output must name the Bolomey model:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "MEETS") {
		t.Errorf("expected a MEETS verdict for the Bolomey example:\n%s", out.String())
	}
}

func TestStrengthCommandInvalidInputNonZero(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	content := `{"waterCementRatio": 0, "cementGrade": "32.5", "ageDays": 28}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	code := Main([]string{"strength", path}, &out, &errb)
	if code == 0 {
		t.Error("expected a non-zero exit for w/c = 0")
	}
	if errb.Len() == 0 {
		t.Error("expected an error message on stderr")
	}
	if !strings.Contains(errb.String(), "waterCementRatio") {
		t.Errorf("stderr %q should name the offending field", errb.String())
	}
}

func TestStrengthCommandNegativeAgeNonZero(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "badage.json")
	content := `{"waterCementRatio": 0.5, "cementGrade": "32.5", "ageDays": -2}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	code := Main([]string{"strength", path}, &out, &errb)
	if code == 0 {
		t.Error("expected a non-zero exit for a negative age")
	}
}

func TestStrengthCommandMissingFileArgument(t *testing.T) {
	var out, errb bytes.Buffer
	code := Main([]string{"strength"}, &out, &errb)
	if code == 0 {
		t.Error("expected a non-zero exit when the file argument is missing")
	}
}

func TestStrengthCommandMissingFileNonZero(t *testing.T) {
	var out, errb bytes.Buffer
	code := Main([]string{"strength", "no-such-file.json"}, &out, &errb)
	if code == 0 {
		t.Error("expected a non-zero exit for a missing file")
	}
}

func TestUnknownSubcommandNonZero(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Main([]string{"frobnicate"}, &out, &errb); code == 0 {
		t.Error("expected a non-zero exit for an unknown subcommand")
	}
}

func TestVersionPrintsVersion(t *testing.T) {
	var out, errb bytes.Buffer
	code := Main([]string{"version"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "abrams-fc") {
		t.Errorf("version output %q must contain the program name", out.String())
	}
}

func TestMaturitySubcommandPrintsFactors(t *testing.T) {
	var out, errb bytes.Buffer
	code := Main([]string{"maturity", "../../example/c30-0p5.json"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "factor") {
		t.Errorf("maturity output must contain factor lines:\n%s", out.String())
	}
}

func TestSweepSubcommandPrintsSeries(t *testing.T) {
	var out, errb bytes.Buffer
	code := Main([]string{"sweep", "../../example/c30-0p5.json"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "w/c 0.40") {
		t.Errorf("sweep output must start at w/c 0.40:\n%s", out.String())
	}
}

func TestCompareSubcommandListsClasses(t *testing.T) {
	var out, errb bytes.Buffer
	code := Main([]string{"compare", "--wc", "0.5"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errb.String())
	}
	for _, g := range []string{"32.5", "42.5", "52.5"} {
		if !strings.Contains(out.String(), g) {
			t.Errorf("compare output misses grade %s:\n%s", g, out.String())
		}
	}
}

func TestCompareRejectsBadWc(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Main([]string{"compare", "--wc", "2"}, &out, &errb); code == 0 {
		t.Error("expected a non-zero exit for --wc above the limit")
	}
}

func TestDesignSubcommandPrintsRequiredRatio(t *testing.T) {
	var out, errb bytes.Buffer
	code := Main([]string{"design", "../../example/c30-0p5.json", "--target", "35"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "required w/c") {
		t.Errorf("design output must contain the required w/c line:\n%s", out.String())
	}
}

func TestVerifySubcommandAllPass(t *testing.T) {
	var out, errb bytes.Buffer
	code := Main([]string{"verify", "../../example/c30-0p5.json"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "all cross rules hold") {
		t.Errorf("verify output must confirm the cross rules:\n%s", out.String())
	}
}

func TestHelpListsSubcommands(t *testing.T) {
	var out, errb bytes.Buffer
	code := Main([]string{"help"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errb.String())
	}
	for _, sub := range []string{"strength", "design", "verify", "maturity"} {
		if !strings.Contains(out.String(), sub) {
			t.Errorf("help output must mention %q", sub)
		}
	}
}

func TestClassifySubcommandPrintsClass(t *testing.T) {
	var out, errb bytes.Buffer
	code := Main([]string{"classify", "../../example/c30-0p5.json"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "class reached") {
		t.Errorf("classify output must contain the class reached line:\n%s", out.String())
	}
}

func TestMilestonesSubcommandPrintsAges(t *testing.T) {
	var out, errb bytes.Buffer
	code := Main([]string{"milestones", "../../example/c30-0p5.json"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "% of f_28") {
		t.Errorf("milestones output must contain milestone lines:\n%s", out.String())
	}
}

func TestExamplesSubcommandListsBundled(t *testing.T) {
	var out, errb bytes.Buffer
	code := Main([]string{"examples"}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "c30-0p5.json") {
		t.Errorf("examples output must list c30-0p5.json:\n%s", out.String())
	}
}
