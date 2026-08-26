package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"euler-col/internal/column"
	"euler-col/internal/strength"
)

type sweepAPIRequest struct {
	Column json.RawMessage `json:"column"`
	Kind   string          `json:"kind"`
	Values []float64       `json:"values"`
}

func handleSweep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var req sweepAPIRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	c, err := column.Parse(req.Column)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	vals := req.Values
	if len(vals) == 0 {
		vals = defaultSweepValues(req.Kind)
	}
	var out strength.SweepResult
	switch req.Kind {
	case "length":
		out, err = strength.SweepLength(c, vals)
	case "factor":
		out, err = strength.SweepFactor(c, vals)
	case "imperfection":
		out, err = strength.SweepImperfection(c, vals)
	default:
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("unknown kind %q", req.Kind))
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func defaultSweepValues(kind string) []float64 {
	switch kind {
	case "length":
		return []float64{2000, 3000, 4000, 5000}
	case "factor":
		return []float64{0.7, 1.0, 1.5, 2.0}
	case "imperfection":
		return []float64{0, 0.002, 0.004, 0.008}
	default:
		return []float64{1, 2}
	}
}

func handlePresets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "GET only")
		return
	}
	writeJSON(w, http.StatusOK, column.Presets)
}
