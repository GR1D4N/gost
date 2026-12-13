package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ a, b, q, r int }{
		{7, 3, 2, 1}, {10, 2, 5, 0}, {5, 7, 0, 5}, {9, 4, 2, 1},
	}
	for _, c := range cases {
		q, r := DivMod(c.a, c.b)
		if q != c.q || r != c.r {
			t.Fatalf("DivMod(%d, %d) = (%d, %d), ожидалось (%d, %d)", c.a, c.b, q, r, c.q, c.r)
		}
	}
}
