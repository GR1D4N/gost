package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		year int
		want bool
	}{
		{2024, true}, {2023, false}, {1900, false}, {2000, true}, {1600, true}, {2100, false},
	}
	for _, c := range cases {
		if got := IsLeapYear(c.year); got != c.want {
			t.Fatalf("IsLeapYear(%d) = %v, ожидалось %v", c.year, got, c.want)
		}
	}
}
