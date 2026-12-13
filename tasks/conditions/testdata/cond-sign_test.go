package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{-42, "negative"}, {-1, "negative"}, {0, "zero"}, {1, "positive"}, {42, "positive"},
	}
	for _, c := range cases {
		if got := Sign(c.n); got != c.want {
			t.Fatalf("Sign(%d) = %q, ожидалось %q", c.n, got, c.want)
		}
	}
}
