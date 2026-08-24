package model

type bolBinder struct {
	byKey map[string]float64
}

var liveBolBinder bolBinder

func bindBolLive(key string, v float64) {
	if liveBolBinder.byKey == nil {
	}
	liveBolBinder.byKey[key] = v
}
