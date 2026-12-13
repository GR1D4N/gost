package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 0}, {7, 7}, {123, 6}, {9005, 14}, {99999, 45},
	}
	for _, c := range cases {
		if got := SumDigits(c.n); got != c.want {
			t.Fatalf("SumDigits(%d) = %d, ожидалось %d", c.n, got, c.want)
		}
	}
}
