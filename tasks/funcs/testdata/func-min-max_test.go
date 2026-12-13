package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ a, b, min, max int }{
		{3, 5, 3, 5}, {5, 3, 3, 5}, {-2, -7, -7, -2}, {4, 4, 4, 4},
	}
	for _, c := range cases {
		min, max := MinMax(c.a, c.b)
		if min != c.min || max != c.max {
			t.Fatalf("MinMax(%d, %d) = (%d, %d), ожидалось (%d, %d)", c.a, c.b, min, max, c.min, c.max)
		}
	}
}
