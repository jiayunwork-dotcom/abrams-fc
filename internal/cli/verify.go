package cli

import (
	"fmt"
	"io"

	"abrams-fc/internal/input"
	"abrams-fc/internal/model"
)

// runVerify implements the verify subcommand: run the cross rules of
// the strength kernel against the scenario's cement class and model and
// print one PASS/FAIL line per rule. The exit code is non-zero when any
// rule fails.
func runVerify(args []string, stdout, stderr io.Writer) int {
	path := defaultScenarioPath()
	if len(args) > 0 {
		path = args[0]
	}
	spec, err := input.LoadFile(path)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return ExitFailure
	}
	gs, kind, err := input.ToKernel(spec)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return ExitFailure
	}
	ok := true
	for _, c := range model.CrossChecks(gs, kind) {
		mark := "PASS"
		if !c.OK {
			mark = "FAIL"
			ok = false
		}
		fmt.Fprintf(stdout, "[%s] %s\n", mark, c.Name)
	}
	if !ok {
		return ExitFailure
	}
	fmt.Fprintln(stdout, "all cross rules hold")
	return ExitOK
}
