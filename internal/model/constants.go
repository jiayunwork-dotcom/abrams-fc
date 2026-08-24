package model

// ModelKind names a concrete 28-day strength formula.
type ModelKind string

const (
	// ModelAbrams selects the law f_c = A / B^(w/c).
	ModelAbrams ModelKind = "abrams"
	// ModelBolomey selects the law f_c = K (c/w - kappa).
	ModelBolomey ModelKind = "bolomey"
)

// Domain limits shared by the strength kernel.
const (
	// MinWaterCement is the smallest water-cement ratio the kernel
	// accepts. Values at or below zero are invalid scenarios.
	MinWaterCement = 0.0
	// MaxWaterCement is the largest water-cement ratio the kernel
	// accepts. Above this limit the mix is no longer workable for
	// a structural element and the scenario is rejected.
	MaxWaterCement = 1.2
	// ReferenceAgeDays is the age at which f(t) equals f_28.
	ReferenceAgeDays = 28.0
	// SevenDays is the early age used by the maturity comparisons.
	SevenDays = 7.0
	// DefaultDesignGrade is the design grade in MPa that is applied
	// when the scenario file omits the field.
	DefaultDesignGrade = 30.0
)

// Model names accepted on the command line and in scenario files.
const (
	ModelNameAbrams  = "abrams"
	ModelNameBolomey = "bolomey"
)
