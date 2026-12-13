package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		nums []int
		want []int
	}{
		{[]int{1, 2, 3, 4, 5, 6}, []int{2, 4, 6}},
		{[]int{-1, -2, 7}, []int{-2}},
		{[]int{1, 3, 5}, []int{}},
	}
	for _, c := range cases {
		got := Evens(c.nums)
		if len(got) != len(c.want) {
			t.Fatalf("Evens(%v) = %v, ожидалось %v", c.nums, got, c.want)
		}
		for i := range c.want {
			if got[i] != c.want[i] {
				t.Fatalf("Evens(%v) = %v, ожидалось %v", c.nums, got, c.want)
			}
		}
	}
}
