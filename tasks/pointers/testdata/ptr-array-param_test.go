package main

import "testing"

func TestTask(t *testing.T) {
	arr := [4]int{1, 2, 3, 4}
	DoubleAll(&arr)
	want := [4]int{2, 4, 6, 8}
	if arr != want {
		t.Fatalf("после DoubleAll arr = %v, ожидалось %v", arr, want)
	}
}
