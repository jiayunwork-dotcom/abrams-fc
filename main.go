// Command abrams-fc checks the compressive strength of a concrete mix
// from a JSON scenario. It reads the water-cement ratio, the cement
// strength class and the age, evaluates the 28-day strength with the
// Abrams or Bolomey law, scales it with the ACI-style age curve and
// compares the result with the design grade.
//
// Usage:
//
//	abrams-fc strength example/c30-0p5.json
//	abrams-fc design example/c30-0p5.json --target 35
//	abrams-fc sweep example/c30-0p5.json
//
// Invalid scenarios are reported on stderr with a non-zero exit status.
package main

import (
	"os"

	"abrams-fc/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:], os.Stdout, os.Stderr))
}
