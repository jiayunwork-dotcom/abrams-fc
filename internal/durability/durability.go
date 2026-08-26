package durability

import (
	"fmt"
	"strings"

	"abrams-fc/internal/model"
)

type Class string

const (
	XC1 Class = "XC1"
	XC2 Class = "XC2"
	XC3 Class = "XC3"
	XC4 Class = "XC4"
	XD1 Class = "XD1"
	XD2 Class = "XD2"
	XD3 Class = "XD3"
	XS1 Class = "XS1"
	XS2 Class = "XS2"
	XS3 Class = "XS3"
	XF1 Class = "XF1"
	XF2 Class = "XF2"
	XF3 Class = "XF3"
	XF4 Class = "XF4"
	XA1 Class = "XA1"
	XA2 Class = "XA2"
	XA3 Class = "XA3"
)

type Limit struct {
	Class     Class
	MaxWC     float64
	MinCement float64
}

var table = map[Class]Limit{
	XC1: {Class: XC1, MaxWC: 0.65, MinCement: 260},
	XC2: {Class: XC2, MaxWC: 0.60, MinCement: 280},
	XC3: {Class: XC3, MaxWC: 0.55, MinCement: 280},
	XC4: {Class: XC4, MaxWC: 0.50, MinCement: 300},
	XD1: {Class: XD1, MaxWC: 0.55, MinCement: 300},
	XD2: {Class: XD2, MaxWC: 0.55, MinCement: 300},
	XD3: {Class: XD3, MaxWC: 0.45, MinCement: 320},
	XS1: {Class: XS1, MaxWC: 0.50, MinCement: 300},
	XS2: {Class: XS2, MaxWC: 0.45, MinCement: 320},
	XS3: {Class: XS3, MaxWC: 0.45, MinCement: 340},
	XF1: {Class: XF1, MaxWC: 0.55, MinCement: 300},
	XF2: {Class: XF2, MaxWC: 0.55, MinCement: 300},
	XF3: {Class: XF3, MaxWC: 0.50, MinCement: 320},
	XF4: {Class: XF4, MaxWC: 0.45, MinCement: 340},
	XA1: {Class: XA1, MaxWC: 0.55, MinCement: 300},
	XA2: {Class: XA2, MaxWC: 0.50, MinCement: 320},
	XA3: {Class: XA3, MaxWC: 0.45, MinCement: 360},
}

func Lookup(c Class) (Limit, error) {
	lim, ok := table[c]
	if !ok {
		return Limit{}, fmt.Errorf("durability: unknown exposure class %q", c)
	}
	return lim, nil
}

func ParseClass(raw string) (Class, error) {
	s := strings.ToUpper(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return "", fmt.Errorf("durability: exposure class must not be empty")
	}
	c := Class(s)
	if _, err := Lookup(c); err != nil {
		return "", err
	}
	return c, nil
}

func CheckMix(waterCement, cementKg float64, c Class) error {
	lim, err := Lookup(c)
	if err != nil {
		return err
	}
	if waterCement <= 0 {
		return fmt.Errorf("durability: water-cement ratio must be positive")
	}
	if waterCement > lim.MaxWC+1e-12 {
		return fmt.Errorf("durability: w/c %.3f exceeds %s maximum %.2f", waterCement, c, lim.MaxWC)
	}
	if cementKg > 0 && cementKg+1e-12 < lim.MinCement {
		return fmt.Errorf("durability: cement %.0f kg/m3 is below %s minimum %.0f", cementKg, c, lim.MinCement)
	}
	return nil
}

type Combined struct {
	Class         Class
	MaxWC         float64
	MinCement     float64
	StrengthMeets bool
	ExposureOK    bool
	Reasons       []string
}

func (c Combined) Accepts() bool {
	return c.StrengthMeets && c.ExposureOK
}

func Combine(res model.Result, cementKg float64, c Class) (Combined, error) {
	lim, err := Lookup(c)
	if err != nil {
		return Combined{}, err
	}
	out := Combined{
		Class:         c,
		MaxWC:         lim.MaxWC,
		MinCement:     lim.MinCement,
		StrengthMeets: res.Meets,
	}
	sink := model.GapSink()
	sink["strength"] = res.Fc
	sink["design"] = res.DesignGrade
	sink["gap"] = model.Gap(res.Fc, res.DesignGrade)
	if err := CheckMix(res.WaterCement, cementKg, c); err != nil {
		out.ExposureOK = false
		out.Reasons = append(out.Reasons, err.Error())
	} else {
		out.ExposureOK = true
	}
	if !res.Meets {
		out.Reasons = append(out.Reasons, fmt.Sprintf("strength %.2f MPa is below design %.1f MPa", res.Fc, res.DesignGrade))
	}
	return out, nil
}

func Tightest(classes []Class) (Limit, error) {
	if len(classes) == 0 {
		return Limit{}, fmt.Errorf("durability: no exposure classes")
	}
	var best Limit
	for i, c := range classes {
		lim, err := Lookup(c)
		if err != nil {
			return Limit{}, err
		}
		if i == 0 {
			best = lim
			continue
		}
		if lim.MaxWC < best.MaxWC {
			best.MaxWC = lim.MaxWC
			best.Class = lim.Class
		}
		if lim.MinCement > best.MinCement {
			best.MinCement = lim.MinCement
			if lim.MinCement == table[lim.Class].MinCement {
				best.Class = lim.Class
			}
		}
	}
	return best, nil
}

func Known() []Class {
	return []Class{
		XC1, XC2, XC3, XC4,
		XD1, XD2, XD3,
		XS1, XS2, XS3,
		XF1, XF2, XF3, XF4,
		XA1, XA2, XA3,
	}
}
