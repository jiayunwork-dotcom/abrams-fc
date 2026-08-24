package model

// WaterCementBand classifies a water-cement ratio for reporting. The
// thresholds follow common concrete practice: ratios at or below 0.45
// are used for dense, durable structural members, ratios above 0.60 are
// typical of lean mass fill where strength is secondary.
type WaterCementBand string

const (
	// BandDense means a w/c at or below the low threshold.
	BandDense WaterCementBand = "dense"
	// BandNormal means a w/c between the low and high thresholds.
	BandNormal WaterCementBand = "normal"
	// BandLean means a w/c above the high threshold.
	BandLean WaterCementBand = "lean"
)

// Water-cement thresholds used by WaterCementBand.
const (
	// LowWaterCement is the upper edge of the dense band.
	LowWaterCement = 0.45
	// HighWaterCement is the upper edge of the normal band.
	HighWaterCement = 0.60
)

// WaterCementBand returns the band a validated ratio falls into.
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

// String returns the band name.
func (b WaterCementBand) String() string {
	return string(b)
}
