package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

func show(res Result) {
	fmt.Println("ARA 1852 — Motorcycle Trip Planner (demo, 2026-12-18)")
	for _, r := range res.Rows {
		fmt.Printf("- %-24s %10v  %s\n", r.Label, r.Value, r.Detail)
	}
	s := res.Summary
	fmt.Printf("total_km=%v · riding_hours=%v · fuel_liters=%v · fuel_cost=%v · refuel_stops=%d · range_per_tank_km=%v · max_weather_risk=%v\n",
		s.TotalKm, s.RidingHours, s.FuelLiters, s.FuelCost, s.RefuelStops, s.RangePerTankKm, s.MaxWeatherRisk)
	for _, note := range res.Notes {
		fmt.Println("* " + note)
	}
}

func main() {
	args := os.Args[1:]
	// Accept (and validate) --lang en|pt|es; CLI output stays in English.
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			args = append(args[:i], args[i+2:]...)
			break
		}
	}
	if len(args) == 0 {
		fmt.Println("usage: ara1852 demo | plan <file.json> | grafico [path] | serve | --version [--lang en|pt|es]")
		return
	}
	switch args[0] {
	case "--version":
		fmt.Println("ara1852 " + version)
	case "demo":
		show(demoResult())
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1852 plan <file.json>")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(raw, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := plan(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		show(res)
	case "grafico":
		svg := chartSVG(demoResult())
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command: "+args[0])
		os.Exit(2)
	}
}
