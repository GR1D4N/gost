package main

import "testing"

func TestTask(t *testing.T) {
	got := ToFloat({{n}})
	if got != float64({{n}}) {
		t.Fatalf("ToFloat(%d) = %v, ожидалось %v", {{n}}, got, float64({{n}}))
	}
}
