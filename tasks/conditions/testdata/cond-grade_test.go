package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		score int
		want  string
	}{
		{100, "A"}, {90, "A"}, {89, "B"}, {75, "B"}, {74, "C"}, {60, "C"}, {59, "F"}, {0, "F"},
	}
	for _, c := range cases {
		if got := Grade(c.score); got != c.want {
			t.Fatalf("Grade(%d) = %q, ожидалось %q", c.score, got, c.want)
		}
	}
}
