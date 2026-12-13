package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{3}, 3},
		{[]int{1, 9, 2}, 9},
		{[]int{-5, -2, -9}, -2},
	}
	for _, c := range cases {
		if got := MaxSlice(c.nums); got != c.want {
			t.Fatalf("MaxSlice(%v) = %d, ожидалось %d", c.nums, got, c.want)
		}
	}
}
