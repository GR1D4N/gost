package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 1}, {1, 1}, {5, 120}, {7, 5040},
	}
	for _, c := range cases {
		if got := FactorialRec(c.n); got != c.want {
			t.Fatalf("FactorialRec(%d) = %d, ожидалось %d", c.n, got, c.want)
		}
	}
}
