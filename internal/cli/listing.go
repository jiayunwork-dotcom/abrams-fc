package cli

import (
	"fmt"
	"io"

	"abrams-fc/internal/input"
	"abrams-fc/internal/report"
)

// runSweep implements the sweep subcommand: list the 28-day strength of
// the scenario's cement class over the standard water-cement grid.
func runSweep(args []string, stdout, stderr io.Writer) int {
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
	fmt.Fprint(stdout, report.SweepTable(gs, kind))
	return ExitOK
}

// runMaturity implements the maturity subcommand: list the age
// development of the scenario's cement class.
func runMaturity(args []string, stdout, stderr io.Writer) int {
	path := defaultScenarioPath()
	if len(args) > 0 {
		path = args[0]
	}
	spec, err := input.LoadFile(path)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return ExitFailure
	}
	gs, err := input.ResolveGrade(spec)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return ExitFailure
	}
	fmt.Fprint(stdout, report.MaturityTable(gs))
	return ExitOK
}
