package model

// CheckResult names one invariant of the kernel and reports whether it
// currently holds.
type CheckResult struct {
	// Name is a short description of the invariant.
	Name string
	// OK reports whether the invariant holds.
	OK bool
}

// CrossChecks runs the three cross rules of the strength kernel. They
// are verified against freshly computed values so that any change of
// the calibration constants that breaks a rule surfaces here:
//
//  1. raising w/c from 0.4 to 0.6 lowers f_c;
//  2. raising the age from 7 d to 28 d raises f_c;
//  3. raising the cement class from 32.5 to 52.5 raises f_c at a
//     fixed water-cement ratio.
func CrossChecks(spec GradeSpec, kind ModelKind) []CheckResult {
	weak, _ := LookupGrade(Grade325)
	strong, _ := LookupGrade(Grade525)
	return []CheckResult{
		{
			Name: "raise w/c from 0.4 to 0.6 lowers f_c",
			OK:   StrengthAt(spec, kind, 0.6) < StrengthAt(spec, kind, 0.4),
		},
		{
			Name: "raise age from 7 d to 28 d raises f_c",
			OK:   MaturityFactor(spec, ReferenceAgeDays) > MaturityFactor(spec, SevenDays),
		},
		{
			Name: "raise grade from 32.5 to 52.5 raises f_c at fixed w/c",
			OK:   StrengthAt(strong, kind, 0.5) > StrengthAt(weak, kind, 0.5),
		},
	}
}
