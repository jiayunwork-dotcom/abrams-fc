package snapshot

import (
	"os"
	"path/filepath"
	"testing"

	"abrams-fc/internal/input"
)

func sampleSpec() input.Spec {
	return input.Spec{
		WaterCement: 0.5,
		CementGrade: "42.5",
		AgeDays:     28,
		DesignGrade: 30,
		Model:       "abrams",
	}
}

func TestSnapshotRoundTripAgrees(t *testing.T) {
	rec, err := Capture(sampleSpec())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "mix.snap.json")
	if err := WriteFile(path, rec); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Matches(rec) {
		t.Fatalf("round-trip mismatch: %+v vs %+v", got, rec)
	}
	if err := got.ReplayAgrees(); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshotTruncationKeepsPriorFile(t *testing.T) {
	rec, err := Capture(sampleSpec())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	good := filepath.Join(dir, "good.json")
	if err := WriteFile(good, rec); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(dir, "trunc.json")
	raw, err := os.ReadFile(good)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 40 {
		t.Fatal("snapshot too small to truncate")
	}
	if err := os.WriteFile(bad, raw[:len(raw)/2], 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(bad); err == nil {
		t.Fatal("truncated JSON must be rejected")
	}
	kept, err := ReadFile(good)
	if err != nil {
		t.Fatal(err)
	}
	if err := kept.ReplayAgrees(); err != nil {
		t.Fatal(err)
	}
	if !kept.Matches(rec) {
		t.Fatal("prior snapshot must still match the live kernel")
	}
}

func TestEmptyFileRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(path, []byte{}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(path); err == nil {
		t.Fatal("empty file must be rejected")
	}
}

func TestCaptureRejectsIllegalSpec(t *testing.T) {
	s := sampleSpec()
	s.WaterCement = 0
	if _, err := Capture(s); err == nil {
		t.Fatal("illegal w/c must not snapshot")
	}
}

func TestSevenDaySnapshotReplays(t *testing.T) {
	s := sampleSpec()
	s.AgeDays = 7
	rec, err := Capture(s)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "7d.json")
	if err := WriteFile(path, rec); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.AgeFactor >= 1 {
		t.Fatalf("7-day factor %v must be below 1", got.AgeFactor)
	}
	if err := got.ReplayAgrees(); err != nil {
		t.Fatal(err)
	}
}
