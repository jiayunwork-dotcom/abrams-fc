package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"abrams-fc/internal/input"
	"abrams-fc/internal/report"
)

// exampleDir is resolved at call time so the listing command works both
// from the repository root and from the package directory in tests.

// runExamples implements the examples subcommand: list every bundled
// scenario file with a short description of its content.
func runExamples(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		fmt.Fprintln(stderr, "examples takes no arguments")
		return ExitUsage
	}
	dir := exampleDirPath()
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Fprintf(stderr, "error: read example dir: %v\n", err)
		return ExitFailure
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".json" {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		path := filepath.Join(dir, name)
		spec, err := input.LoadFile(path)
		if err != nil {
			fmt.Fprintf(stdout, "%s: <invalid: %v>\n", name, err)
			continue
		}
		gs, kind, err := input.ToKernel(spec)
		if err != nil {
			fmt.Fprintf(stdout, "%s: <invalid: %v>\n", name, err)
			continue
		}
		wc, age, design := spec.KernelValues()
		res := computeResult(gs, kind, wc, age, design)
		fmt.Fprintf(stdout, "%-24s %s verdict=%s\n",
			name, report.SummaryLine(res), report.SummaryVerdict(res))
	}
	return ExitOK
}

// runClassify implements the classify subcommand: load a scenario,
// compute the strength and print the standard strength class it
// reaches.
func runClassify(args []string, stdout, stderr io.Writer) int {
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
	wc, age, design := spec.KernelValues()
	res := computeResult(gs, kind, wc, age, design)
	fmt.Fprint(stdout, report.ClassificationTable(res.Fc))
	return ExitOK
}

// runMilestones implements the milestones subcommand: print the ages at
// which the maturity factor of the scenario's cement class reaches the
// standard milestones.
func runMilestones(args []string, stdout, stderr io.Writer) int {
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
	fmt.Fprint(stdout, report.MilestoneTable(gs))
	return ExitOK
}
