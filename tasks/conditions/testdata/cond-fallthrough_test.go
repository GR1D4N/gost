package main

import "testing"

func TestTask(t *testing.T) {
	cases := map[int]int{1: 60, 2: 50, 3: 30, 4: 0}
	for zone, want := range cases {
		if got := Shipping(zone); got != want {
			t.Fatalf("Shipping(%d) = %d, ожидалось %d", zone, got, want)
		}
	}
}
