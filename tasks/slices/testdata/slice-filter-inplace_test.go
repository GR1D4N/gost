package main

import "testing"

func TestTask(t *testing.T) {
	got := FilterEven([]int{1, 2, 3, 4, 6})
	want := []int{2, 4, 6}
	if len(got) != len(want) {
		t.Fatalf("FilterEven = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("FilterEven = %v, ожидалось %v", got, want)
		}
	}
}
