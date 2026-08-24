package cli

import (
	"os"

	"abrams-fc/internal/model"
)

// computeResult is the shared kernel call used by every subcommand that
// renders a strength result. Keeping it in one place guarantees that
// all commands evaluate the exact same numbers.
func computeResult(gs model.GradeSpec, kind model.ModelKind, wc, age, design float64) model.Result {
	return model.Compute(gs, kind, wc, age, design)
}

// defaultScenarioPath returns a usable path for the bundled example.
// The CLI is usually invoked from the repository root, but tests run
// from the package directory, so both locations are probed and the
// first existing file wins.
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

// exampleDirPath returns the bundled example directory, probing the
// working directory and the repository root the same way
// defaultScenarioPath does.
func exampleDirPath() string {
	for _, c := range []string{"example", "../../example"} {
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			return c
		}
	}
	return "example"
}
