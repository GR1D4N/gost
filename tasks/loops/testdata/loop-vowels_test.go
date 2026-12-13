package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"", 0}, {"go", 1}, {"hello", 2}, {"aeiou", 5}, {"rhythm", 0},
	}
	for _, c := range cases {
		if got := CountVowels(c.s); got != c.want {
			t.Fatalf("CountVowels(%q) = %d, ожидалось %d", c.s, got, c.want)
		}
	}
}
