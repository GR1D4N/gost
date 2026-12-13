package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 1}, {1, 1}, {5, 120}, {6, 720}, {10, 3628800},
	}
	for _, c := range cases {
		if got := Factorial(c.n); got != c.want {
			t.Fatalf("Factorial(%d) = %d, ожидалось %d", c.n, got, c.want)
		}
	}
}
