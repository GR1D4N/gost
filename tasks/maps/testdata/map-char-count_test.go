package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	got := CharCount("hello")
	want := map[rune]int{'h': 1, 'e': 1, 'l': 2, 'o': 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CharCount(%q) = %v, ожидалось %v", "hello", got, want)
	}
	got = CharCount("")
	if len(got) != 0 {
		t.Fatalf("CharCount(%q) = %v, ожидалась пустая мапа", "", got)
	}
}
