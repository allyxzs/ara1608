package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestDemoSeries(t *testing.T) {
	r, err := compute(demoInput())
	if err != nil { t.Fatal(err) }
	if math.Abs(r.SeriesReqOhm-790) > 0.001 { t.Fatalf("series=%v want 790", r.SeriesReqOhm) }
	if r.ParallelReqOhm >= r.SeriesReqOhm { t.Fatal("parallel must be smaller than series") }
}
func TestInvalid(t *testing.T) {
	if _, err := compute(Input{12, 0, 220, 470}); err == nil { t.Fatal("expected error") }
}
func TestGraficoDeterministicAndFile(t *testing.T) {
	if graficoSVG() != graficoSVG() { t.Fatal("not deterministic") }
	b, err := os.ReadFile("assets/grafico.svg")
	if err != nil { t.Fatal(err) }
	if string(b) != graficoSVG() { t.Fatal("grafico.svg differs from generated") }
}
func TestTrilingualPage(t *testing.T) {
	for _, tok := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", `"title"`, "f_voltage_v", "r_parallel_req_ohm"} {
		if !strings.Contains(paginaHTML, tok) { t.Fatalf("page missing %s", tok) }
	}
	// each i18n key appears once per language (en/pt/es)
	if c := strings.Count(paginaHTML, `"f_voltage_v":`); c != 3 { t.Fatalf("f_voltage_v count=%d want 3", c) }
	if c := strings.Count(paginaHTML, `"r_series_req_ohm":`); c != 3 { t.Fatalf("r_series count=%d want 3", c) }
}
func TestReadmesAndAssets(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil { t.Fatal(err) }
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), link) { t.Fatalf("%s missing %s", f, link) }
		}
	}
	for _, f := range []string{"assets/logo.svg", "assets/print.png", "assets/demo.gif", "assets/grafico.svg"} {
		fi, err := os.Stat(f)
		if err != nil || fi.Size() < 100 { t.Fatalf("asset %s: %v", f, err) }
	}
}
