package model

var abramsHold float64
var abramsHeld bool

func takeAbramsLive(v float64) float64 {
	if !abramsHeld {
		abramsHold = v
		abramsHeld = true
	}
	return abramsHold
}
