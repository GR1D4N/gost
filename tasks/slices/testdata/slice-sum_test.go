package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{nil, 0}, {[]int{5}, 5}, {[]int{1, 2, 3, 4}, 10}, {[]int{-1, 1, -2, 2}, 0},
	}
	for _, c := range cases {
		if got := SumSlice(c.nums); got != c.want {
			t.Fatalf("SumSlice(%v) = %d, ожидалось %d", c.nums, got, c.want)
		}
	}
}
