package cli

import (
	"fmt"
	"io"
)

// Exit codes returned by the CLI.
const (
	// ExitOK means the command completed successfully.
	ExitOK = 0
	// ExitFailure means the scenario or the kernel rejected the input.
	ExitFailure = 1
	// ExitUsage means the command line itself was malformed.
	ExitUsage = 2
)

// Main dispatches the subcommands and returns the process exit code.
// All output goes to the supplied writers, which keeps the CLI
// testable without a subprocess.
func Main(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, Usage())
		return ExitUsage
	}
	switch args[0] {
	case "strength":
		return runStrength(args[1:], stdout, stderr)
	case "design":
		return runDesign(args[1:], stdout, stderr)
	case "sweep":
		return runSweep(args[1:], stdout, stderr)
	case "maturity":
		return runMaturity(args[1:], stdout, stderr)
	case "compare":
		return runCompare(args[1:], stdout, stderr)
	case "verify":
		return runVerify(args[1:], stdout, stderr)
	case "examples":
		return runExamples(args[1:], stdout, stderr)
	case "classify":
		return runClassify(args[1:], stdout, stderr)
	case "milestones":
		return runMilestones(args[1:], stdout, stderr)
	case "version", "-v", "--version":
		fmt.Fprintf(stdout, "abrams-fc %s\n", Version)
		return ExitOK
	case "help", "-h", "--help":
		fmt.Fprint(stdout, Help())
		return ExitOK
	default:
		fmt.Fprintf(stderr, "abrams-fc: unknown subcommand %q\n\n%s", args[0], Usage())
		return ExitUsage
	}
}
