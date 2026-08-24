package cli

import (
	"fmt"
	"io"

	"abrams-fc/internal/input"
	"abrams-fc/internal/model"
	"abrams-fc/internal/report"
)

// runStrength implements the strength subcommand: load the scenario,
// evaluate the strength kernel and print the rendered result.
func runStrength(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "strength requires a scenario file path")
		return ExitUsage
	}
	if len(args) > 1 {
		fmt.Fprintf(stderr, "strength takes one file path, got %d arguments\n", len(args))
		return ExitUsage
	}
	spec, err := input.LoadFile(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return ExitFailure
	}
	gs, kind, err := input.ToKernel(spec)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return ExitFailure
	}
	wc, age, design := spec.KernelValues()
	res := model.Compute(gs, kind, wc, age, design)
	fmt.Fprint(stdout, report.Render(res))
	return ExitOK
}
