package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	got := AppendUnique([]int{1, 2, 3}, 2)
	if !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("AppendUnique([1 2 3], 2) = %v, ожидалось [1 2 3]", got)
	}
	got = AppendUnique([]int{1, 2, 3}, 4)
	if !reflect.DeepEqual(got, []int{1, 2, 3, 4}) {
		t.Fatalf("AppendUnique([1 2 3], 4) = %v, ожидалось [1 2 3 4]", got)
	}
	got = AppendUnique(nil, 7)
	if !reflect.DeepEqual(got, []int{7}) {
		t.Fatalf("AppendUnique(nil, 7) = %v, ожидалось [7]", got)
	}
}
