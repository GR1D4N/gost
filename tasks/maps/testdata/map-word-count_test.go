package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	got := WordCount([]string{"go", "is", "go", "fast", "go"})
	want := map[string]int{"go": 3, "is": 1, "fast": 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("WordCount(...) = %v, ожидалось %v", got, want)
	}
	if len(WordCount(nil)) != 0 {
		t.Fatal("WordCount(nil) должен возвращать пустую мапу")
	}
}
