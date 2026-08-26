package model

import (
	"fmt"
	"math"
)

const (
	FractileK5        = 1.64
	DefaultStdDevMPa  = 4.0
	ReadyMixStdDevMPa = 5.0
	EN1992MeanOffset  = 8.0
	CubeCylinderRatio = 0.80
	MinSampleCount    = 2
)

func MeanToCharacteristic(fcm, sigma float64) (float64, error) {
	if fcm <= 0 || math.IsNaN(fcm) || math.IsInf(fcm, 0) {
		return 0, fmt.Errorf("characteristic: mean strength must be positive, got %v", fcm)
	}
	if sigma < 0 || math.IsNaN(sigma) || math.IsInf(sigma, 0) {
		return 0, fmt.Errorf("characteristic: standard deviation must be non-negative, got %v", sigma)
	}
	return fcm - FractileK5*sigma, nil
}

func CharacteristicToMean(fck, sigma float64) (float64, error) {
	if fck <= 0 || math.IsNaN(fck) || math.IsInf(fck, 0) {
		return 0, fmt.Errorf("characteristic: fck must be positive, got %v", fck)
	}
	if sigma < 0 || math.IsNaN(sigma) || math.IsInf(sigma, 0) {
		return 0, fmt.Errorf("characteristic: standard deviation must be non-negative, got %v", sigma)
	}
	return fck + FractileK5*sigma, nil
}

func EN1992Mean(fck float64) (float64, error) {
	if fck <= 0 {
		return 0, fmt.Errorf("characteristic: fck must be positive, got %v", fck)
	}
	return fck + EN1992MeanOffset, nil
}

func CubeToCylinder(fcCube float64) (float64, error) {
	if fcCube <= 0 {
		return 0, fmt.Errorf("characteristic: cube strength must be positive, got %v", fcCube)
	}
	return fcCube * CubeCylinderRatio, nil
}

func CylinderToCube(fcCyl float64) (float64, error) {
	if fcCyl <= 0 {
		return 0, fmt.Errorf("characteristic: cylinder strength must be positive, got %v", fcCyl)
	}
	return fcCyl / CubeCylinderRatio, nil
}

func RequiredMean(fck, sigma float64) (float64, error) {
	return CharacteristicToMean(fck, sigma)
}

func MeetsCharacteristic(fcm, fck, sigma float64) (bool, error) {
	fckHat, err := MeanToCharacteristic(fcm, sigma)
	if err != nil {
		return false, err
	}
	if fck <= 0 {
		return false, fmt.Errorf("characteristic: design fck must be positive, got %v", fck)
	}
	return fckHat+1e-12 >= fck, nil
}

func SampleStdDev(values []float64) (float64, error) {
	if len(values) < MinSampleCount {
		return 0, fmt.Errorf("characteristic: need at least %d samples, got %d", MinSampleCount, len(values))
	}
	var sum float64
	for i, v := range values {
		if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, fmt.Errorf("characteristic: sample %d is not a positive strength", i)
		}
		sum += v
	}
	mean := sum / float64(len(values))
	var ss float64
	for _, v := range values {
		d := v - mean
		ss += d * d
	}
	return math.Sqrt(ss / float64(len(values)-1)), nil
}

func SampleMean(values []float64) (float64, error) {
	if len(values) == 0 {
		return 0, fmt.Errorf("characteristic: empty sample")
	}
	var sum float64
	for i, v := range values {
		if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, fmt.Errorf("characteristic: sample %d is not a positive strength", i)
		}
		sum += v
	}
	return sum / float64(len(values)), nil
}

func CharacteristicFromSamples(values []float64) (float64, error) {
	mean, err := SampleMean(values)
	if err != nil {
		return 0, err
	}
	sigma, err := SampleStdDev(values)
	if err != nil {
		return 0, err
	}
	return MeanToCharacteristic(mean, sigma)
}

func TensileFromCharacteristic(fck float64) (float64, error) {
	if fck <= 0 {
		return 0, fmt.Errorf("characteristic: fck must be positive, got %v", fck)
	}
	if fck <= 50 {
		return 0.30 * math.Pow(fck, 2.0/3.0), nil
	}
	fcm, err := EN1992Mean(fck)
	if err != nil {
		return 0, err
	}
	return 2.12 * math.Log(1.0+fcm/10.0), nil
}
