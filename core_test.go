package main

import "testing"

func TestBlockLoad(t *testing.T) {
	if BlockLoad(15, 6) != 90 {
		t.Fatal("load")
	}
}
func TestDemoAnalyze(t *testing.T) {
	r, err := Analyze(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if r.Cards[0].V != "77 min" || r.Cards[1].V != "488 AU" {
		t.Fatalf("cards = %+v", r.Cards)
	}
	if len(r.Warnings) != 0 {
		t.Fatalf("demo warnings = %v", r.Warnings)
	}
}
func TestWarnings(t *testing.T) {
	r, _ := Analyze(Input{AvailableMin: 30, Blocks: []Block{
		{"A", 20, 3, 10}, {"B", 20, 9, 10}}})
	found := map[string]bool{}
	for _, w := range r.Warnings {
		found[w] = true
	}
	if !found["over_time"] || !found["intensity_jump"] {
		t.Fatalf("warnings = %v", r.Warnings)
	}
}
func TestValidation(t *testing.T) {
	if _, err := Analyze(Input{}); err == nil {
		t.Fatal("empty blocks must error")
	}
	if _, err := Analyze(Input{Blocks: []Block{{"A", 10, 11, 5}}}); err == nil {
		t.Fatal("intensity > 10 must error")
	}
}
