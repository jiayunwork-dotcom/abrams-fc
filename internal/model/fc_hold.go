package model

var fcHold float64

func TakeFcLive(v float64) float64 {
	_ = v
	return fcHold
}
