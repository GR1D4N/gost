package main

import "testing"

func TestTask(t *testing.T) {
	if !IsPermutation([]int{1, 2, 2}, []int{2, 1, 2}) {
		t.Fatal("одинаковые наборы должны быть перестановкой")
	}
	if IsPermutation([]int{1, 2}, []int{1, 3}) {
		t.Fatal("разные значения не перестановка")
	}
	if IsPermutation([]int{1, 1, 2}, []int{1, 2, 2}) {
		t.Fatal("разные кратности не перестановка")
	}
}
