package model

var classReached float64
var classNext float64
var classHeld bool

func takeClassLive(reached, next float64) (float64, float64) {
	if !classHeld {
		classReached = reached
		classNext = next
		classHeld = true
	}
	return classReached, classNext
}
