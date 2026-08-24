package cli

import (
	"fmt"
	"io"
	"strconv"

	"abrams-fc/internal/input"
	"abrams-fc/internal/report"
)

// runDesign implements the design subcommand: solve the water-cement
// ratio needed to reach a target 28-day strength. The cement class and
// the model come from the scenario file; the target defaults to the
// design grade of the scenario unless --target is given.
func runDesign(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "design requires a scenario file path")
		return ExitUsage
	}
	path := args[0]
	target := 0.0
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--target":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "--target requires a number")
				return ExitUsage
			}
			v, err := strconv.ParseFloat(args[i+1], 64)
			if err != nil {
				fmt.Fprintf(stderr, "invalid --target value %q\n", args[i+1])
				return ExitUsage
			}
			target = v
			i++
		default:
			fmt.Fprintf(stderr, "unexpected argument %q\n", args[i])
			return ExitUsage
		}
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
	if target <= 0 {
		target = spec.DesignGrade
	}
	fmt.Fprint(stdout, report.DesignTable(gs, kind, target))
	return ExitOK
}
