package main

import "testing"

func TestTask(t *testing.T) {
	double := func(x int) int { return x * 2 }
	inc := func(x int) int { return x + 1 }
	if got := Compose(double, inc)(3); got != 8 {
		t.Fatalf("Compose(double, inc)(3) = %d", got)
	}
}
