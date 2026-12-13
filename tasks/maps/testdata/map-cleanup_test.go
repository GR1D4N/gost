package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	m := map[string]int{"a": 1, "b": 0, "c": 3, "d": 0}
	Cleanup(m)
	want := map[string]int{"a": 1, "c": 3}
	if !reflect.DeepEqual(m, want) {
		t.Fatalf("после Cleanup мапа = %v, ожидалось %v", m, want)
	}
}
