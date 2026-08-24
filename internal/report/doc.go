// Package report formats the strength kernel output for the terminal.
// It owns no physics; it only renders the numbers produced by the model
// package so the CLI stays a thin wiring layer. The rendered lines are
// stable enough for scripts to grep: every numeric field appears on its
// own line with a label and an explicit unit, and verdict lines always
// contain the words MEETS or BELOW.
package report
