package main

import (
	"fmt"
	"math"
	"sort"
)

type Leg struct {
	Label   string  `json:"label"`
	Km      float64 `json:"km"`
	AvgKmh  float64 `json:"avg_kmh"`
	RainMm  float64 `json:"rain_mm"`
	WindKmh float64 `json:"wind_kmh"`
}
type Input struct {
	TankLiters       float64 `json:"tank_liters"`
	ConsumptionKmL   float64 `json:"consumption_km_l"`
	FuelPrice        float64 `json:"fuel_price"`
	StartFuelPercent float64 `json:"start_fuel_percent"`
	Legs             []Leg   `json:"legs"`
}
type Row struct {
	Label  string  `json:"label"`
	Value  float64 `json:"value"`
	Detail string  `json:"detail"`
}
type Summary struct {
	TotalKm        float64 `json:"total_km"`
	RidingHours    float64 `json:"riding_hours"`
	FuelLiters     float64 `json:"fuel_liters"`
	FuelCost       float64 `json:"fuel_cost"`
	RefuelStops    int     `json:"refuel_stops"`
	RangePerTankKm float64 `json:"range_per_tank_km"`
	MaxWeatherRisk float64 `json:"max_weather_risk"`
}
type Result struct {
	Rows    []Row    `json:"rows"`
	Summary Summary  `json:"summary"`
	Notes   []string `json:"notes"`
}

func r2(x float64) float64 { return math.Round(x*100) / 100 }

func weatherRisk(leg Leg) float64 {
	risk := leg.RainMm*4 + leg.WindKmh*0.8
	if risk > 100 {
		risk = 100
	}
	return r2(risk)
}

func plan(in Input) (Result, error) {
	if len(in.Legs) == 0 {
		return Result{}, fmt.Errorf("at least one leg is required")
	}
	if in.TankLiters <= 0 || in.ConsumptionKmL <= 0 {
		return Result{}, fmt.Errorf("tank_liters and consumption_km_l must be positive")
	}
	fuel := in.TankLiters * in.StartFuelPercent / 100
	var res Result
	riskiest := ""
	for _, leg := range in.Legs {
		if leg.AvgKmh <= 0 {
			return Result{}, fmt.Errorf("leg %q: avg_kmh must be positive", leg.Label)
		}
		need := leg.Km / in.ConsumptionKmL
		refueled := false
		for need > fuel {
			// Fill up before the leg (repeat only if a leg exceeds a full tank).
			res.Summary.RefuelStops++
			fuel = in.TankLiters
			refueled = true
			if need > fuel {
				fuel = 0
				need -= in.TankLiters
			}
		}
		fuel -= leg.Km / in.ConsumptionKmL
		if fuel < 0 {
			fuel = 0
		}
		hours := leg.Km / leg.AvgKmh
		risk := weatherRisk(leg)
		if risk > res.Summary.MaxWeatherRisk {
			res.Summary.MaxWeatherRisk = risk
			riskiest = leg.Label
		}
		res.Summary.TotalKm += leg.Km
		res.Summary.RidingHours += hours
		res.Summary.FuelLiters += leg.Km / in.ConsumptionKmL
		detail := fmt.Sprintf("%.1f h riding · %.1f L fuel · weather risk %.0f/100 · tank after %.1f L", hours, leg.Km/in.ConsumptionKmL, risk, fuel)
		if refueled {
			detail += " · refuel before this leg"
		}
		res.Rows = append(res.Rows, Row{Label: leg.Label, Value: r2(leg.Km), Detail: detail})
	}
	res.Summary.TotalKm = r2(res.Summary.TotalKm)
	res.Summary.RidingHours = r2(res.Summary.RidingHours)
	res.Summary.FuelCost = r2(res.Summary.FuelLiters * in.FuelPrice)
	res.Summary.FuelLiters = r2(res.Summary.FuelLiters)
	res.Summary.RangePerTankKm = r2(in.TankLiters * in.ConsumptionKmL)
	res.Notes = []string{
		fmt.Sprintf("Riskiest leg for weather: %s (risk %.0f/100).", riskiest, res.Summary.MaxWeatherRisk),
		fmt.Sprintf("%d refuel stop(s) planned so the tank never runs dry.", res.Summary.RefuelStops),
	}
	sort.SliceStable(res.Rows, func(i, j int) bool { return false })
	return res, nil
}

func demoInput() Input {
	return Input{TankLiters: 17, ConsumptionKmL: 21, FuelPrice: 5.89, StartFuelPercent: 80, Legs: []Leg{
		{Label: "City exit", Km: 64, AvgKmh: 72, RainMm: 0, WindKmh: 18},
		{Label: "Mountain pass", Km: 118, AvgKmh: 54, RainMm: 4, WindKmh: 32},
		{Label: "Coastal highway", Km: 156, AvgKmh: 88, RainMm: 1, WindKmh: 41},
		{Label: "Inland return", Km: 142, AvgKmh: 79, RainMm: 0, WindKmh: 22},
		{Label: "Home stretch", Km: 58, AvgKmh: 66, RainMm: 2, WindKmh: 15},
	}}
}
func demoResult() Result {
	res, err := plan(demoInput())
	if err != nil {
		panic(err)
	}
	return res
}
