package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		v    any
		want string
	}{
		{42, "int"}, {"go", "string"}, {3.14, "other"}, {true, "other"},
	}
	for _, c := range cases {
		if got := Describe(c.v); got != c.want {
			t.Fatalf("Describe(%v) = %q, ожидалось %q", c.v, got, c.want)
		}
	}
}
