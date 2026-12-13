package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{nil, 0},
		{[]int{5}, 5},
		{[]int{1, 2, 3}, 6},
		{[]int{-1, 1, 10}, 10},
	}
	for _, c := range cases {
		if got := SumAll(c.nums...); got != c.want {
			t.Fatalf("SumAll(%v...) = %d, ожидалось %d", c.nums, got, c.want)
		}
	}
}
