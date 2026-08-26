package store

import (
	"path/filepath"
	"testing"

	"euler-col/internal/column"
)

func pinned() *column.Column {
	return &column.Column{
		Name:                  "pinned IPE200",
		Length:                3000,
		MomentInertia:         1.42e6,
		Area:                  2850,
		ElasticModulus:        210000,
		YieldStrength:         235,
		EffectiveLengthFactor: 1.0,
		PerryImperfection:     0.002,
	}
}

func TestWriteReadStore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.json")
	cols := []*column.Column{pinned()}
	if err := WriteFile(path, cols); err != nil {
		t.Fatal(err)
	}
	f, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Records) != 1 || f.Records[0].DesignCapacity <= 0 {
		t.Fatalf("records = %+v", f.Records)
	}
}

func TestVerifyFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "verify.json")
	cols := []*column.Column{pinned()}
	if err := WriteFile(path, cols); err != nil {
		t.Fatal(err)
	}
	if err := VerifyFile(path, cols, 1e-6); err != nil {
		t.Fatal(err)
	}
}
