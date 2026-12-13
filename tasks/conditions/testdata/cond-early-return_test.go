package main

import "testing"

func TestTask(t *testing.T) {
	cases := map[int]string{-2: "neg", 0: "zero", 3: "pos"}
	for in, want := range cases {
		if got := Classify(in); got != want {
			t.Fatalf("Classify(%d) = %q, ожидалось %q", in, got, want)
		}
	}
}
