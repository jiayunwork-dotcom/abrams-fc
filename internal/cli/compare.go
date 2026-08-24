package cli

import (
	"fmt"
	"io"
	"strconv"

	"abrams-fc/internal/model"
	"abrams-fc/internal/report"
)

// runCompare implements the compare subcommand: list all cement classes
// at a fixed water-cement ratio under a selectable model. The --wc
// flag chooses the ratio, --model chooses the strength law.
func runCompare(args []string, stdout, stderr io.Writer) int {
	waterCement := 0.5
	kind := model.ModelAbrams
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--wc":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "--wc requires a number")
				return ExitUsage
			}
			v, err := strconv.ParseFloat(args[i+1], 64)
			if err != nil {
				fmt.Fprintf(stderr, "invalid --wc value %q\n", args[i+1])
				return ExitUsage
			}
			if !model.ValidWaterCement(v) {
				fmt.Fprintf(stderr, "--wc must be in (0, %.1f], got %v\n", model.MaxWaterCement, v)
				return ExitUsage
			}
			waterCement = v
			i++
		case "--model":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "--model requires a name")
				return ExitUsage
			}
			resolved, ok := model.ResolveModel(args[i+1])
			if !ok {
				fmt.Fprintf(stderr, "unknown model %q (supported: %s, %s)\n",
					args[i+1], model.ModelNameAbrams, model.ModelNameBolomey)
				return ExitUsage
			}
			kind = resolved
			i++
		default:
			fmt.Fprintf(stderr, "unexpected argument %q\n", args[i])
			return ExitUsage
		}
	}
	fmt.Fprint(stdout, report.GradeTable(waterCement, kind))
	return ExitOK
}
