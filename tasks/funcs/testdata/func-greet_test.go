package main

import "testing"

func TestTask(t *testing.T) {
	cases := map[string]string{
		"Gopher": "Привет, Gopher!",
		"Мир":    "Привет, Мир!",
		"":       "Привет, !",
	}
	for in, want := range cases {
		if got := Greet(in); got != want {
			t.Fatalf("Greet(%q) = %q, ожидалось %q", in, got, want)
		}
	}
}
