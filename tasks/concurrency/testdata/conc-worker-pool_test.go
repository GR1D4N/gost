package main

import "testing"

func TestTask(t *testing.T) {
	got := SquareAll([]int{1, 2, 3, 4})
	want := []int{1, 4, 9, 16}
	if len(got) != len(want) {
		t.Fatalf("SquareAll = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("SquareAll = %v, ожидалось %v", got, want)
		}
	}
}
