package main

import "testing"

func TestTask(t *testing.T) {
	nums := []int{10, 20, 30, 40}
	got := Take(nums, 2)
	if len(got) != 2 || got[0] != 10 || got[1] != 20 {
		t.Fatalf("Take(%v, 2) = %v, ожидалось [10 20]", nums, got)
	}
	got = Take(nums, 10)
	if len(got) != 4 {
		t.Fatalf("Take(%v, 10) = %v, ожидалось 4 элемента", nums, got)
	}
	got = Take(nums, 0)
	if len(got) != 0 {
		t.Fatalf("Take(%v, 0) = %v, ожидалось 0 элементов", nums, got)
	}
}
