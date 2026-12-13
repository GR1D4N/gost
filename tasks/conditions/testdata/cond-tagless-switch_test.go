package main

import "testing"

func TestTask(t *testing.T) {
	cases := map[int]int{-3: 0, 0: 1, 4: 5}
	for in, want := range cases {
		if got := Bump(in); got != want {
			t.Fatalf("Bump(%d) = %d, ожидалось %d", in, got, want)
		}
	}
}
