package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	in := map[string]int{"a": 1, "b": 2, "c": 3}
	want := map[int]string{1: "a", 2: "b", 3: "c"}
	if got := Invert(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("Invert(%v) = %v, ожидалось %v", in, got, want)
	}
}
