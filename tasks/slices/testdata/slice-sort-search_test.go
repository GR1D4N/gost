package main

import "testing"

func TestTask(t *testing.T) {
	nums := []int{1, 3, 5, 7}
	if got := FirstAtLeast(nums, 4); got != 2 {
		t.Fatalf("FirstAtLeast(..., 4) = %d", got)
	}
	if got := FirstAtLeast(nums, 8); got != 4 {
		t.Fatalf("FirstAtLeast(..., 8) = %d", got)
	}
}
