package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	cases := []struct {
		nums []int
		i    int
		want []int
	}{
		{[]int{1, 2, 3, 4}, 1, []int{1, 3, 4}},
		{[]int{1, 2, 3}, 0, []int{2, 3}},
		{[]int{1, 2, 3}, 2, []int{1, 2}},
	}
	for _, c := range cases {
		got := RemoveAt(c.nums, c.i)
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("RemoveAt(%v, %d) = %v, ожидалось %v", c.nums, c.i, got, c.want)
		}
	}
}
