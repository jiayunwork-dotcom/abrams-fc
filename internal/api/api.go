package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"abrams-fc/internal/input"
	"abrams-fc/internal/model"
	"abrams-fc/internal/report"
)

type Server struct {
	mux  *http.ServeMux
	addr string
}

type Config struct {
	Addr string
}

type strengthResponse struct {
	Report string  `json:"report"`
	FcMPa  float64 `json:"fc_mpa"`
	F28MPa float64 `json:"f28_mpa"`
	Meets  bool    `json:"meets"`
	Factor float64 `json:"age_factor"`
}

type designResponse struct {
	FcMPa       float64 `json:"fc_mpa"`
	DesignGrade float64 `json:"design_grade"`
	Meets       bool    `json:"meets"`
	GapMPa      float64 `json:"gap_mpa"`
	WaterCement float64 `json:"water_cement"`
}

func DefaultConfig() Config {
	return Config{Addr: ":8080"}
}

func New(cfg Config) *Server {
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	s := &Server{mux: http.NewServeMux(), addr: cfg.Addr}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) Addr() string { return s.addr }

func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/strength", s.handleStrength)
	s.mux.HandleFunc("/api/design", s.handleDesign)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) handleStrength(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	res, err := computeFromBody(r)
	if err != nil {
		writeMapped(w, err)
		return
	}
	notes := model.ResultNotes()
	notes["fc_mpa"] = res.Fc
	notes["f28_mpa"] = res.F28
	notes["age_factor"] = res.AgeFactor
	writeJSON(w, strengthResponse{
		Report: report.Render(res),
		FcMPa:  res.Fc,
		F28MPa: res.F28,
		Meets:  res.Meets,
		Factor: res.AgeFactor,
	})
}

func (s *Server) handleDesign(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	res, err := computeFromBody(r)
	if err != nil {
		writeMapped(w, err)
		return
	}
	writeJSON(w, designResponse{
		FcMPa:       res.Fc,
		DesignGrade: res.DesignGrade,
		Meets:       res.Meets,
		GapMPa:      model.Gap(res.Fc, res.DesignGrade),
		WaterCement: res.WaterCement,
	})
}

type requestError struct {
	code int
	msg  string
}

func (e *requestError) Error() string { return e.msg }

func computeFromBody(r *http.Request) (model.Result, error) {
	var spec input.Spec
	if err := readJSON(r, &spec); err != nil {
		return model.Result{}, &requestError{code: http.StatusBadRequest, msg: err.Error()}
	}
	prepared, err := input.Prepare(spec)
	if err != nil {
		return model.Result{}, &requestError{code: http.StatusUnprocessableEntity, msg: err.Error()}
	}
	gs, kind, err := input.ToKernel(prepared)
	if err != nil {
		return model.Result{}, &requestError{code: http.StatusUnprocessableEntity, msg: err.Error()}
	}
	wc, age, design := prepared.KernelValues()
	return model.Compute(gs, kind, wc, age, design), nil
}

func writeMapped(w http.ResponseWriter, err error) {
	if re, ok := err.(*requestError); ok {
		httpError(w, re.code, re.msg)
		return
	}
	httpError(w, http.StatusInternalServerError, err.Error())
}

func readJSON(r *http.Request, v interface{}) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}
	if len(body) == 0 {
		return fmt.Errorf("empty request body")
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("parse JSON: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
