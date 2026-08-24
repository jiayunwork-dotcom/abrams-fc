package model

var matHold float64
var matHeld bool

func takeMatLive(v float64) float64 {
	if !matHeld {
		matHold = v
		matHeld = true
	}
	return matHold
}
