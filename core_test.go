package main

import (
	"math"
	"testing"
)

func TestDemo(t *testing.T) {
	r, err := compute(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if r.Verdict != "pilot" {
		t.Fatalf("verdict %q, want pilot", r.Verdict)
	}
	if len(r.Metrics) != 6 {
		t.Fatalf("metrics %d", len(r.Metrics))
	}
	if math.Abs(r.Metrics[0].Value-50.9) > 0.011 {
		t.Fatalf("first metric %v, want 50.9", r.Metrics[0].Value)
	}
}

func TestInvalid(t *testing.T) {
	in := demoInput()
	in.AreaM2 = 0
	if _, err := compute(in); err == nil {
		t.Fatal("expected error for zero area_m2")
	}
}

func TestChartDeterministic(t *testing.T) {
	if chartSVG() != chartSVG() {
		t.Fatal("chart not deterministic")
	}
}
