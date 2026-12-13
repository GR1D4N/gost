package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	got := Apply([]int{1, 2, 3}, func(n int) int { return n * n })
	want := []int{1, 4, 9}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Apply(...) = %v, ожидалось %v", got, want)
	}
	got = Apply([]int{2, 4}, func(n int) int { return n + 1 })
	want = []int{3, 5}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Apply(...) = %v, ожидалось %v", got, want)
	}
}
