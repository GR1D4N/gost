package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{2, 3, 3}, {3, 2, 3}, {-1, -5, -1}, {0, 0, 0}, {100, 99, 100},
	}
	for _, c := range cases {
		if got := Max(c.a, c.b); got != c.want {
			t.Fatalf("Max(%d, %d) = %d, ожидалось %d", c.a, c.b, got, c.want)
		}
	}
}
