package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ s, want string }{
		{"", ""}, {"go", "og"}, {"hello", "olleh"}, {"gost", "tsog"},
	}
	for _, c := range cases {
		if got := ReverseString(c.s); got != c.want {
			t.Fatalf("ReverseString(%q) = %q, ожидалось %q", c.s, got, c.want)
		}
	}
}
