package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 0}, {1, 1}, {5, 15}, {10, 55}, {100, 5050},
	}
	for _, c := range cases {
		if got := SumTo(c.n); got != c.want {
			t.Fatalf("SumTo(%d) = %d, ожидалось %d", c.n, got, c.want)
		}
	}
}
