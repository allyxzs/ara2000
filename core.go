// ARA 2000 — Future Architect · Home Robots. Local-first, standard library only.
package main

import (
	"errors"
	"math"
)

type Input struct {
	AreaM2 float64 `json:"area_m2"`
	Rooms float64 `json:"rooms"`
	Residents float64 `json:"residents"`
	Pets float64 `json:"pets"`
	TasksDay float64 `json:"tasks_day"`
	Privacy float64 `json:"privacy"`
	BudgetK float64 `json:"budget_k"`
	Stairs float64 `json:"stairs"`
}

type Metric struct {
	Key   string  `json:"key"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

type Result struct {
	Metrics  []Metric `json:"metrics"`
	Warnings []string `json:"warnings"`
	Verdict  string   `json:"verdict"`
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
func round2(v float64) float64       { return math.Round(v*100) / 100 }

func demoInput() Input { return Input{AreaM2: 120, Rooms: 6, Residents: 3, Pets: 1, TasksDay: 8, Privacy: 7, BudgetK: 18, Stairs: 1} }

func compute(in Input) (Result, error) {
	if in.AreaM2 <= 0 || in.Rooms <= 0 || in.TasksDay < 0 || in.Privacy < 0 || in.Privacy > 10 {
		return Result{}, errors.New("area_m2/rooms must be positive and privacy within 0-10")
	}
	readiness := clamp(28+in.TasksDay*3.2+in.Rooms*2.1+math.Min(in.BudgetK, 30)*0.5-in.Stairs*11-in.Pets*3.5-in.Privacy*1.4, 0, 100)
	risk := clamp(18+in.Stairs*16+in.Pets*7+in.Privacy*3.2+math.Max(0, in.TasksDay-10)*2-in.Rooms*1.2, 0, 100)
	hours := in.TasksDay * 0.42 * 7 * (readiness / 100)
	robots := math.Ceil(in.TasksDay/6 + in.Rooms/8)
	monthly := robots*42 + in.TasksDay*6
	exposure := clamp(in.Privacy*6+in.TasksDay*2.2-10, 0, 100)
	w := []string{}
	if in.Stairs > 0 { w = append(w, "stairs") }
	if in.Privacy >= 7 { w = append(w, "privacy_high") }
	if in.Pets > 0 { w = append(w, "pets") }
	if in.BudgetK < robots*6 { w = append(w, "budget_low") }
	verdict := "wait"
	if readiness >= 65 && risk < 55 { verdict = "ready" } else if readiness >= 45 { verdict = "pilot" }
	return Result{Metrics: []Metric{
		{"readiness_pct", round2(readiness), "%"}, {"risk_pct", round2(risk), "%"},
		{"hours_saved_week", round2(hours), "h"}, {"robots_suggested", round2(robots), ""},
		{"monthly_cost", round2(monthly), ""}, {"privacy_exposure_pct", round2(exposure), "%"},
	}, Warnings: w, Verdict: verdict}, nil
}
