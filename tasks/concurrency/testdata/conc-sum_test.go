package main

import "testing"

func TestTask(t *testing.T) {
	nums := make([]int, 1000)
	for i := range nums {
		nums[i] = i + 1
	}
	if got := SumConcurrent(nums); got != 500500 {
		t.Fatalf("SumConcurrent(1..1000) = %d, ожидалось 500500", got)
	}
	if got := SumConcurrent(nil); got != 0 {
		t.Fatalf("SumConcurrent(nil) = %d, ожидалось 0", got)
	}
}
