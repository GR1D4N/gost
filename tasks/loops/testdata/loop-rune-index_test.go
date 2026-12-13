package main

import "testing"

func TestTask(t *testing.T) {
	got := RunePositions("привет")
	want := []int{0, 2, 4, 6, 8, 10}
	if len(got) != len(want) {
		t.Fatalf("RunePositions = %v, ожидалось %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("RunePositions = %v, ожидалось %v", got, want)
		}
	}
}
