package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	cases := []struct {
		nums []int
		want []int
	}{
		{[]int{1, 2, 1, 3, 2}, []int{1, 2, 3}},
		{[]int{5, 5, 5}, []int{5}},
		{[]int{1, 1, 2, 3, 3, 3, 4}, []int{1, 2, 3, 4}},
	}
	for _, c := range cases {
		got := Unique(c.nums)
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("Unique(%v) = %v, ожидалось %v", c.nums, got, c.want)
		}
	}
}
