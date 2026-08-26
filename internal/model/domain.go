package model

type WaterCementBand string

const (
	BandDense  WaterCementBand = "dense"
	BandNormal WaterCementBand = "normal"
	BandLean   WaterCementBand = "lean"
)

const (
	LowWaterCement  = 0.45
	HighWaterCement = 0.60
)

func ClassifyWaterCement(wc float64) WaterCementBand {
	switch {
	case wc <= LowWaterCement:
		return BandDense
	case wc <= HighWaterCement:
		return BandNormal
	default:
		return BandLean
	}
}

func (b WaterCementBand) String() string {
	return string(b)
}
