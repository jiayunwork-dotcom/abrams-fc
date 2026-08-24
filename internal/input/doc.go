// Package input reads a concrete strength scenario from a JSON file
// and validates every field before the kernel is allowed to evaluate
// it.
//
// The accepted scenario shape is:
//
//	{
//	  "waterCementRatio": 0.5,
//	  "cementGrade": "32.5",
//	  "ageDays": 28,
//	  "designGradeMpa": 30,
//	  "model": "abrams"
//	}
//
// designGradeMpa and model are optional; a missing design grade falls
// back to 30 MPa and a missing model selects the Abrams law. Every
// other field is required and validated, and violations are reported
// as a ValidationError that keeps the offending field name so the CLI
// can show it verbatim.
package input
