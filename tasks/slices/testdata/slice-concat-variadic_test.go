package main

import "testing"

func TestTask(t *testing.T) {
	got := Concat([]int{1, 2}, nil, []int{3}, []int{})
	want := []int{1, 2, 3}
	if len(got) != len(want) {
		t.Fatalf("Concat = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Concat = %v, ожидалось %v", got, want)
		}
	}
}
