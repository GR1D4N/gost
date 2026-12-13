package main

import "testing"

func TestTask(t *testing.T) {
	a := map[string]int{"b": 2, "a": 1, "c": 3}
	b := map[string]int{"c": 0, "a": 5, "z": 9}
	got := CommonKeys(a, b)
	want := []string{"a", "c"}
	if len(got) != len(want) {
		t.Fatalf("CommonKeys = %v, ожидалось %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("CommonKeys = %v, ожидалось %v", got, want)
		}
	}
}
