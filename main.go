package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const versao = "1.0.0"

func printResult(res Result) {
	for _, c := range res.Cards {
		fmt.Printf("%s: %s\n", c.K, c.V)
	}
	for _, r := range res.Rows {
		fmt.Printf("- %s", r.Label)
		for _, c := range r.Cells {
			fmt.Printf(" | %s", c)
		}
		fmt.Println()
	}
	for _, w := range res.Warnings {
		fmt.Printf("warning: %s\n", w)
	}
}

func main() {
	args := os.Args[1:]
	lang := "en"
	filtered := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
		} else {
			filtered = append(filtered, args[i])
		}
	}
	_ = lang
	if len(filtered) == 0 {
		fmt.Println("usage: ara1780 demo|analyze <file.json>|grafico [path]|serve|--version [--lang en|pt|es]")
		os.Exit(2)
	}
	switch filtered[0] {
	case "--version", "version":
		fmt.Printf("ara1780 %s\n", versao)
	case "demo":
		fmt.Println("ARA 1780 — Coach Session Planner (demo, fixed offline data)")
		res, err := Analyze(DemoInput())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "analyze":
		if len(filtered) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1780 analyze <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(filtered[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := Analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "grafico":
		out := "assets/grafico.svg"
		if len(filtered) > 1 {
			out = filtered[1]
		}
		if err := os.WriteFile(out, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", filtered[0])
		os.Exit(2)
	}
}
