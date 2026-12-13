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
		{[]int{1, 2, 3}, []int{3, 2, 1}},
		{[]int{7}, []int{7}},
		{[]int{}, []int{}},
	}
	for _, c := range cases {
		got := ReverseSlice(c.nums)
		if len(got) != len(c.want) {
			t.Fatalf("ReverseSlice(%v) = %v, ожидалось %v", c.nums, got, c.want)
		}
		for i := range c.want {
			if got[i] != c.want[i] {
				t.Fatalf("ReverseSlice(%v) = %v, ожидалось %v", c.nums, got, c.want)
			}
		}
	}
	if !reflect.DeepEqual(ReverseSlice(nil), []int{}) && len(ReverseSlice(nil)) != 0 {
		t.Fatal("ReverseSlice(nil) должен иметь длину 0")
	}
}
