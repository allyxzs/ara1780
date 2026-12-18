package main

import (
	"fmt"
	"math"
)

type Block struct {
	Label     string  `json:"label"`
	Minutes   float64 `json:"minutes"`
	Intensity float64 `json:"intensity"`
	Players   int     `json:"players"`
}
type Input struct {
	AvailableMin float64 `json:"available_min"`
	Blocks       []Block `json:"blocks"`
}
type Card struct {
	K string `json:"k"`
	V string `json:"v"`
}
type Row struct {
	Label string   `json:"label"`
	Cells []string `json:"cells"`
}
type Result struct {
	Cards    []Card   `json:"cards"`
	Rows     []Row    `json:"rows"`
	Warnings []string `json:"warnings"`
}

// BlockLoad is session load in arbitrary units: minutes x intensity (1-10).
func BlockLoad(minutes, intensity float64) float64 { return minutes * intensity }

func Analyze(in Input) (Result, error) {
	if len(in.Blocks) == 0 {
		return Result{}, fmt.Errorf("blocks must not be empty")
	}
	if in.AvailableMin < 0 {
		return Result{}, fmt.Errorf("available_min must not be negative")
	}
	var totMin, totLoad float64
	rows := []Row{}
	warns := []string{}
	prev := -1.0
	for i, b := range in.Blocks {
		if b.Minutes <= 0 {
			return Result{}, fmt.Errorf("block %d: minutes must be positive", i)
		}
		if b.Intensity < 1 || b.Intensity > 10 {
			return Result{}, fmt.Errorf("block %d: intensity must be 1-10", i)
		}
		if prev >= 0 && math.Abs(b.Intensity-prev) > 3 {
			warns = appendUnique(warns, "intensity_jump")
		}
		prev = b.Intensity
		load := BlockLoad(b.Minutes, b.Intensity)
		totMin += b.Minutes
		totLoad += load
		label := b.Label
		if label == "" {
			label = fmt.Sprintf("Block %d", i+1)
		}
		rows = append(rows, Row{Label: label, Cells: []string{
			fmt.Sprintf("%.0f min", b.Minutes),
			fmt.Sprintf("%.0f / 10", b.Intensity),
			fmt.Sprintf("%.0f AU", load)}})
	}
	if in.AvailableMin > 0 && totMin > in.AvailableMin {
		warns = appendUnique(warns, "over_time")
	}
	return Result{
		Cards: []Card{
			{"total_min", fmt.Sprintf("%.0f min", totMin)},
			{"total_load", fmt.Sprintf("%.0f AU", totLoad)},
			{"avg_intensity", fmt.Sprintf("%.1f / 10", totLoad/totMin)},
			{"blocks", fmt.Sprintf("%d", len(in.Blocks))},
		},
		Rows: rows, Warnings: warns,
	}, nil
}

func appendUnique(s []string, v string) []string {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}

func DemoInput() Input {
	return Input{AvailableMin: 90, Blocks: []Block{
		{"Warm-up", 12, 4, 18},
		{"Rondo", 15, 6, 18},
		{"Small-sided game", 24, 8, 16},
		{"Finishing", 18, 7, 18},
		{"Cool-down", 8, 4, 18},
	}}
}

func DemoSeries() ([]string, []float64) {
	labels := []string{"Warm-up", "Rondo", "Small-sided", "Finishing", "Cool-down"}
	values := []float64{}
	for _, b := range DemoInput().Blocks {
		values = append(values, BlockLoad(b.Minutes, b.Intensity))
	}
	return labels, values
}
