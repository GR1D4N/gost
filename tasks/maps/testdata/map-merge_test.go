package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	a := map[string]int{"a": 1, "b": 2}
	b := map[string]int{"b": 20, "c": 3}
	want := map[string]int{"a": 1, "b": 20, "c": 3}
	if got := Merge(a, b); !reflect.DeepEqual(got, want) {
		t.Fatalf("Merge(%v, %v) = %v, ожидалось %v", a, b, got, want)
	}
}
