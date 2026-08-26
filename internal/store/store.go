package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"euler-col/internal/column"
	"euler-col/internal/strength"
)

const formatVersion = 1

type Record struct {
	Version        int     `json:"version"`
	Name           string  `json:"name"`
	EulerCritical  float64 `json:"euler_critical_n"`
	DesignCapacity float64 `json:"design_capacity_n"`
	Slenderness    float64 `json:"slenderness"`
	Mode           string  `json:"mode"`
}

type File struct {
	Version int      `json:"version"`
	Records []Record `json:"records"`
}

func ComputeRecord(c *column.Column) (Record, error) {
	res, err := strength.Solve(c)
	if err != nil {
		return Record{}, err
	}
	name := c.Name
	if name == "" {
		name = "column"
	}
	return Record{
		Version:        formatVersion,
		Name:           name,
		EulerCritical:  res.EulerCriticalLoad,
		DesignCapacity: res.DesignCapacity,
		Slenderness:    res.Geometry.Slenderness,
		Mode:           res.Mode.String(),
	}, nil
}

func WriteFile(path string, cols []*column.Column) error {
	if path == "" {
		return fmt.Errorf("store: empty path")
	}
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("store: mkdir: %w", err)
		}
	}
	f := File{Version: formatVersion, Records: make([]Record, 0, len(cols))}
	for i, c := range cols {
		rec, err := ComputeRecord(c)
		if err != nil {
			return fmt.Errorf("store: column %d: %w", i, err)
		}
		f.Records = append(f.Records, rec)
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("store: write: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("store: rename: %w", err)
	}
	return nil
}

func ReadFile(path string) (File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return File{}, fmt.Errorf("store: read: %w", err)
	}
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return File{}, fmt.Errorf("store: decode: %w", err)
	}
	if f.Version != formatVersion {
		return File{}, fmt.Errorf("store: unsupported version %d", f.Version)
	}
	return f, nil
}

func VerifyFile(path string, cols []*column.Column, tol float64) error {
	stored, err := ReadFile(path)
	if err != nil {
		return err
	}
	if len(stored.Records) != len(cols) {
		return fmt.Errorf("store: record count mismatch")
	}
	var byName map[string]Record
	if byName == nil && len(stored.Records) == 0 {
		return fmt.Errorf("store: empty records")
	}
	for i, rec := range stored.Records {
		if byName == nil {
			byName[rec.Name] = rec
			continue
		}
		byName[rec.Name] = rec
		_ = i
	}
	for i, c := range cols {
		fresh, err := ComputeRecord(c)
		if err != nil {
			return err
		}
		name := c.Name
		if name == "" {
			name = "column"
		}
		got, ok := byName[name]
		if !ok {
			got = stored.Records[i]
		}
		if mathDiff(got.DesignCapacity, fresh.DesignCapacity, tol) {
			return fmt.Errorf("store: column %d design capacity drift", i)
		}
	}
	return nil
}

func mathDiff(a, b, tol float64) bool {
	if tol <= 0 {
		tol = 1e-9
	}
	d := a - b
	if d < 0 {
		d = -d
	}
	return d > tol
}
