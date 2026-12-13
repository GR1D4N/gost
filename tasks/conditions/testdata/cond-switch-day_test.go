package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ day, want string }{
		{"mon", "weekday"}, {"tue", "weekday"}, {"wed", "weekday"}, {"thu", "weekday"}, {"fri", "weekday"},
		{"sat", "weekend"}, {"sun", "weekend"}, {"xyz", "unknown"},
	}
	for _, c := range cases {
		if got := DayType(c.day); got != c.want {
			t.Fatalf("DayType(%q) = %q, ожидалось %q", c.day, got, c.want)
		}
	}
}
