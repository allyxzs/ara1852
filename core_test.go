package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDemoTotals(t *testing.T) {
	res := demoResult()
	if res.Summary.TotalKm != 538 {
		t.Fatalf("total km = %v, want 538", res.Summary.TotalKm)
	}
	if len(res.Rows) != 5 {
		t.Fatalf("rows = %d, want 5", len(res.Rows))
	}
}
func TestRefuelPlanned(t *testing.T) {
	res := demoResult()
	if res.Summary.RefuelStops < 1 {
		t.Fatalf("expected at least one refuel stop, got %d", res.Summary.RefuelStops)
	}
}
func TestWeatherRiskCap(t *testing.T) {
	if got := weatherRisk(Leg{RainMm: 50, WindKmh: 200}); got != 100 {
		t.Fatalf("risk = %v, want capped 100", got)
	}
}
func TestRangePerTank(t *testing.T) {
	if got := demoResult().Summary.RangePerTankKm; got != 357 {
		t.Fatalf("range = %v, want 357", got)
	}
}
func TestEmptyLegsRejected(t *testing.T) {
	if _, err := plan(Input{TankLiters: 10, ConsumptionKmL: 20}); err == nil {
		t.Fatal("expected error for empty legs")
	}
}
func TestDeterministic(t *testing.T) {
	a, _ := json.Marshal(demoResult())
	b, _ := json.Marshal(demoResult())
	if string(a) != string(b) || chartSVG(demoResult()) != chartSVG(demoResult()) {
		t.Fatal("demo/chart not deterministic")
	}
}
func TestI18nDictionaries(t *testing.T) {
	start := strings.Index(paginaHTML, "const I18N=")
	end := strings.Index(paginaHTML[start:], ";\n")
	var d map[string]map[string]string
	if err := json.Unmarshal([]byte(paginaHTML[start+len("const I18N="):start+end]), &d); err != nil {
		t.Fatal(err)
	}
	if len(d) != 3 {
		t.Fatalf("languages = %d, want 3", len(d))
	}
	for lang, dict := range d {
		if len(dict) != len(d["en"]) {
			t.Fatalf("%s has %d keys, en has %d", lang, len(dict), len(d["en"]))
		}
		for k := range d["en"] {
			if _, ok := dict[k]; !ok {
				t.Fatalf("%s missing key %s", lang, k)
			}
		}
	}
	for _, token := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage"} {
		if !strings.Contains(paginaHTML, token) {
			t.Fatalf("page missing %s", token)
		}
	}
}
func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(raw), other) {
				t.Fatalf("%s does not link %s", f, other)
			}
		}
	}
}
