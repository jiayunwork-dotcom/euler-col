package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"euler-col/internal/column"
	"euler-col/internal/report"
	"euler-col/internal/strength"
)

type Config struct {
	Addr string
}

func ListenAndServe(cfg Config) error {
	return http.ListenAndServe(cfg.Addr, New())
}

func New() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/info", handleInfo)
	mux.HandleFunc("/api/buck", handleBuck)
	mux.HandleFunc("/api/check", handleCheck)
	mux.HandleFunc("/api/design", handleDesign)
	mux.HandleFunc("/api/sweep", handleSweep)
	mux.HandleFunc("/api/presets", handlePresets)
	return mux
}

func FormatAddr(addr string) string {
	port := ParsePort(addr)
	if port == 0 {
		return addr
	}
	return fmt.Sprintf("http://0.0.0.0:%d", port)
}

func ParsePort(addr string) int {
	parts := strings.Split(addr, ":")
	if len(parts) < 2 {
		return 0
	}
	p, _ := strconv.Atoi(parts[len(parts)-1])
	return p
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "GET only")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "GET only")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"name":    "euler-col",
		"version": "1.0.0",
		"api":     "/api/buck",
	})
}

type buckResponse struct {
	Column            *column.Column `json:"column"`
	EulerCriticalLoad float64        `json:"euler_critical_load_n"`
	DesignCapacity    float64        `json:"design_capacity_n"`
	PerryDefect       float64        `json:"perry_defect"`
	DesignStress      float64        `json:"design_stress_mpa"`
	Mode              string         `json:"mode"`
	Slenderness       float64        `json:"slenderness"`
	LimitSlenderness  float64        `json:"limit_slenderness"`
}

func handleBuck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	c, err := readColumn(r.Body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := strength.Solve(c)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	live := res.Column
	_ = live.Length
	writeJSON(w, http.StatusOK, buckResponse{
		Column:            live,
		EulerCriticalLoad: res.EulerCriticalLoad,
		DesignCapacity:    res.DesignCapacity,
		PerryDefect:       res.PerryDefect,
		DesignStress:      res.DesignStress,
		Mode:              res.Mode.String(),
		Slenderness:       res.Geometry.Slenderness,
		LimitSlenderness:  res.Geometry.LimitingSlenderness,
	})
}

func handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	c, err := readColumn(r.Body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	rules, err := report.BuildRulesReport(c)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rules.Checks)
}

type designRequest struct {
	Column   json.RawMessage `json:"column"`
	TargetKN float64         `json:"target_kn"`
}

func handleDesign(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var req designRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	c, err := column.Parse(req.Column)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.TargetKN <= 0 {
		writeErr(w, http.StatusBadRequest, "target_kn must be positive")
		return
	}
	d, err := report.BuildDesignReport(c, req.TargetKN*column.NewtonsPerKilonewton)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func readColumn(r io.Reader) (*column.Column, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return column.Parse(data)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
