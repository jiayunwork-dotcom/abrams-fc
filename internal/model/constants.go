package model

type ModelKind string

const (
	ModelAbrams  ModelKind = "abrams"
	ModelBolomey ModelKind = "bolomey"
	ModelFeret   ModelKind = "feret"
)

const (
	MinWaterCement     = 0.0
	MaxWaterCement     = 1.2
	ReferenceAgeDays   = 28.0
	SevenDays          = 7.0
	DefaultDesignGrade = 30.0
)

const (
	ModelNameAbrams  = "abrams"
	ModelNameBolomey = "bolomey"
	ModelNameFeret   = "feret"
)
