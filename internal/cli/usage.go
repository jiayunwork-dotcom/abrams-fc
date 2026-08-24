package cli

const usage = "usage: abrams-fc <strength|design|sweep|maturity|compare|verify|classify|milestones|examples|version|help> [args]"

// Usage returns the one-line usage hint printed on usage errors.
func Usage() string {
	return usage + "\n"
}

// Help returns the full subcommand reference.
func Help() string {
	return `abrams-fc evaluates concrete strength from the water-cement ratio.

Subcommands:
  strength <file.json>            compute f_c, the age factor and the
                                  design grade verdict for a scenario
  design <file.json> [--target M] solve the w/c needed to reach a target
                                  28-day strength (default: scenario grade)
  sweep <file.json>               list 28-day strength over w/c 0.40-0.80
  maturity <file.json>            list the age development of the cement
  compare [--wc 0.5] [--model abrams]
                                  compare cement classes at a fixed w/c
  verify <file.json>              run the cross rules of the kernel
  classify <file.json>            print the standard strength class reached
  milestones <file.json>          print the ages at 50-90% of f_28
  examples                        list the bundled example scenarios
  version                         print the version
  help                            show this help

Scenario JSON fields:
  waterCementRatio  w/c, required, 0 < w/c <= 1.2
  cementGrade       cement class, required (32.5, 42.5, 52.5)
  ageDays           age in days, required and positive
  designGradeMpa    design grade in MPa, optional, default 30
  model             "abrams" (default) or "bolomey"

Example:
  abrams-fc strength example/c30-0p5.json
`
}
