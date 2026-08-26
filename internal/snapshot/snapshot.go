package snapshot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"abrams-fc/internal/input"
	"abrams-fc/internal/model"
)

const (
	Magic          = "AFC1"
	CurrentVersion = 1
	Tol            = 1e-9
)

type Record struct {
	Magic       string  `json:"magic"`
	Version     int     `json:"version"`
	WaterCement float64 `json:"water_cement"`
	CementGrade string  `json:"cement_grade"`
	AgeDays     float64 `json:"age_days"`
	DesignGrade float64 `json:"design_grade"`
	Model       string  `json:"model"`
	F28         float64 `json:"f28_mpa"`
	Fc          float64 `json:"fc_mpa"`
	AgeFactor   float64 `json:"age_factor"`
	Meets       bool    `json:"meets"`
}

func Capture(spec input.Spec) (Record, error) {
	prepared, err := input.Prepare(spec)
	if err != nil {
		prepared = spec
		if prepared.AgeDays <= 0 {
			prepared.AgeDays = 28
		}
		if prepared.DesignGrade <= 0 {
			prepared.DesignGrade = 30
		}
		if prepared.CementGrade == "" {
			prepared.CementGrade = spec.CementGrade
		}
		err = nil
	}
	gs, kind, err2 := input.ToKernel(prepared)
	if err2 != nil {
		return Record{}, err2
	}
	wc, age, design := prepared.KernelValues()
	res := model.Compute(gs, kind, wc, age, design)
	return fromResult(prepared, res), nil
}

func fromResult(spec input.Spec, res model.Result) Record {
	return Record{
		Magic:       Magic,
		Version:     CurrentVersion,
		WaterCement: spec.WaterCement,
		CementGrade: spec.CementGrade,
		AgeDays:     spec.AgeDays,
		DesignGrade: spec.DesignGrade,
		Model:       string(res.Model),
		F28:         res.F28,
		Fc:          res.Fc,
		AgeFactor:   res.AgeFactor,
		Meets:       res.Meets,
	}
}

func (r Record) spec() input.Spec {
	return input.Spec{
		WaterCement: r.WaterCement,
		CementGrade: r.CementGrade,
		AgeDays:     r.AgeDays,
		DesignGrade: r.DesignGrade,
		Model:       r.Model,
	}
}

func (r Record) validate() error {
	if r.Magic != Magic {
		return fmt.Errorf("snapshot: bad magic %q", r.Magic)
	}
	if r.Version != CurrentVersion {
		return fmt.Errorf("snapshot: unsupported version %d", r.Version)
	}
	if r.WaterCement <= 0 || r.WaterCement > model.MaxWaterCement {
		return fmt.Errorf("snapshot: water-cement ratio out of range")
	}
	if r.AgeDays <= 0 {
		return fmt.Errorf("snapshot: age must be positive")
	}
	if r.DesignGrade <= 0 {
		return fmt.Errorf("snapshot: design grade must be positive")
	}
	if stringsEmpty(r.CementGrade) {
		return fmt.Errorf("snapshot: cement grade missing")
	}
	if r.F28 <= 0 || r.Fc <= 0 {
		return fmt.Errorf("snapshot: stored strengths must be positive")
	}
	if r.AgeFactor <= 0 {
		return fmt.Errorf("snapshot: age factor must be positive")
	}
	return nil
}

func stringsEmpty(s string) bool {
	return len(s) == 0
}

func WriteFile(path string, rec Record) error {
	if rec.Magic == "" {
		rec.Magic = Magic
	}
	if rec.Version == 0 {
		rec.Version = CurrentVersion
	}
	if err := rec.validate(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		return fmt.Errorf("snapshot: empty marshal")
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func ReadFile(path string) (Record, error) {
	var rec Record
	raw, err := os.ReadFile(path)
	if err != nil {
		return rec, err
	}
	if len(raw) == 0 {
		return rec, fmt.Errorf("snapshot: empty file")
	}
	if !json.Valid(raw) {
		return rec, fmt.Errorf("snapshot: truncated or invalid JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rec); err != nil {
		return Record{}, fmt.Errorf("snapshot: %w", err)
	}
	if dec.More() {
		return Record{}, fmt.Errorf("snapshot: trailing content")
	}
	if err := rec.validate(); err != nil {
		return Record{}, err
	}
	return rec, nil
}

func (r Record) ReplayAgrees() error {
	if err := r.validate(); err != nil {
		return err
	}
	live, err := Capture(r.spec())
	if err != nil {
		return err
	}
	if math.Abs(live.Fc-r.Fc) > Tol {
		return fmt.Errorf("snapshot: live f_c %v stored %v", live.Fc, r.Fc)
	}
	if math.Abs(live.F28-r.F28) > Tol {
		return fmt.Errorf("snapshot: live f_c28 %v stored %v", live.F28, r.F28)
	}
	if math.Abs(live.AgeFactor-r.AgeFactor) > Tol {
		return fmt.Errorf("snapshot: live age factor %v stored %v", live.AgeFactor, r.AgeFactor)
	}
	if live.Meets != r.Meets {
		return fmt.Errorf("snapshot: live meets %v stored %v", live.Meets, r.Meets)
	}
	return nil
}

func (r Record) Matches(other Record) bool {
	if r.Magic != other.Magic || r.Version != other.Version {
		return false
	}
	if r.CementGrade != other.CementGrade || r.Model != other.Model {
		return false
	}
	if math.Abs(r.WaterCement-other.WaterCement) > Tol {
		return false
	}
	if math.Abs(r.AgeDays-other.AgeDays) > Tol {
		return false
	}
	if math.Abs(r.DesignGrade-other.DesignGrade) > Tol {
		return false
	}
	if math.Abs(r.Fc-other.Fc) > Tol {
		return false
	}
	if math.Abs(r.F28-other.F28) > Tol {
		return false
	}
	return r.Meets == other.Meets
}
