package main

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestDescribeBasic(t *testing.T) {
	s := describe([]float64{1, 2, 3, 4, 5})
	if s.Count != 5 || !near(s.Mean, 3) || !near(s.Variance, 2) || s.Min != 1 || s.Max != 5 {
		t.Fatalf("%+v", s)
	}
}

func TestDescribeEmpty(t *testing.T) {
	if s := describe(nil); s != (Summary{}) {
		t.Fatalf("пустая выборка: %+v", s)
	}
}

func TestDescribeLargeOffset(t *testing.T) {
	// классическая формула E[x^2]-E[x]^2 здесь теряет точность, Уэлфорд — нет
	s := describe([]float64{1e9 + 4, 1e9 + 7, 1e9 + 13, 1e9 + 16})
	if !near(s.Variance, 22.5) {
		t.Fatalf("variance=%v", s.Variance)
	}
}
