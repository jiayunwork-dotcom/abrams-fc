package cli

import (
	"os"

	"abrams-fc/internal/model"
)

func computeResult(gs model.GradeSpec, kind model.ModelKind, wc, age, design float64) model.Result {
	return model.Compute(gs, kind, wc, age, design)
}

func defaultScenarioPath() string {
	for _, c := range []string{
		"example/c30-0p5.json",
		"../../example/c30-0p5.json",
	} {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return "example/c30-0p5.json"
}

func exampleDirPath() string {
	for _, c := range []string{"example", "../../example"} {
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			return c
		}
	}
	return "example"
}
