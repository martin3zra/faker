package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSpec(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "spec.yaml")
	spec := "model: invoice\ncount: 2\nprops:\n  - id: uuid\n  - amount: int between:1,9\nstate:\n  - paid\n"
	if err := os.WriteFile(path, []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func readOut(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRunGenFormats(t *testing.T) {
	spec := writeSpec(t)
	dir := t.TempDir()
	for _, format := range []string{"json", "csv", "sql"} {
		out := filepath.Join(dir, format+".out")
		err := runGen([]string{"-f", spec, "-seed", "1", "-format", format, "-table", "t", "-o", out})
		if err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		if fi, _ := os.Stat(out); fi == nil || fi.Size() == 0 {
			t.Fatalf("%s: no output", format)
		}
	}
}

func TestRunGenCountOverride(t *testing.T) {
	spec := writeSpec(t)
	dir := t.TempDir()
	out := filepath.Join(dir, "o.json")
	if err := runGen([]string{"-f", spec, "-n", "5", "-o", out}); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(readOut(t, dir, "o.json"), "amount"); n != 5 {
		t.Fatalf("want 5 rows, got %d", n)
	}
}

func TestRunGenErrors(t *testing.T) {
	if err := runGen([]string{}); err == nil {
		t.Error("missing -f should error")
	}
	spec := writeSpec(t)
	if err := runGen([]string{"-f", spec, "-format", "xml"}); err == nil {
		t.Error("bad format should error")
	}
}

func TestRunCodegenToFile(t *testing.T) {
	spec := writeSpec(t)
	dir := t.TempDir()
	for _, asBuilder := range []bool{false, true} {
		out := filepath.Join(dir, "gen.go")
		if err := runCodegen([]string{"-f", spec, "-pkg", "m", "-o", out}, asBuilder); err != nil {
			t.Fatalf("builder=%v: %v", asBuilder, err)
		}
		src := readOut(t, dir, "gen.go")
		if !strings.Contains(src, "type Invoice struct") {
			t.Fatalf("builder=%v: struct missing", asBuilder)
		}
		if asBuilder && !strings.Contains(src, "func NewInvoice") {
			t.Fatal("builder constructor missing")
		}
	}
}

func TestRunCodegenMissingSpec(t *testing.T) {
	if err := runCodegen([]string{}, true); err == nil {
		t.Error("missing spec should error")
	}
}
