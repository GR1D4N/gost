package main

import "testing"

func TestTask(t *testing.T) {
	got := Countdown(4)
	want := []int{4, 3, 2, 1}
	if len(got) != len(want) {
		t.Fatalf("Countdown(4) = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Countdown(4) = %v, ожидалось %v", got, want)
		}
	}
}
