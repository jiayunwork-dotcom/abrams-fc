// Package cli wires the scenario loader, the strength kernel and the
// report formatter behind the abrams-fc command line. It owns argument
// parsing and exit codes only; every numeric value printed comes from
// the model package.
//
// Exit codes are stable: 0 for success, 1 for a scenario or kernel
// failure, 2 for a usage error. Errors are written to stderr so scripts
// can rely on both the message and the process result.
package cli
