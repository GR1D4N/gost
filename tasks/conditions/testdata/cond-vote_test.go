package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		age     int
		citizen bool
		want    bool
	}{
		{18, true, true}, {17, true, false}, {30, false, false}, {65, true, true},
	}
	for _, c := range cases {
		if got := CanVote(c.age, c.citizen); got != c.want {
			t.Fatalf("CanVote(%d, %v) = %v, ожидалось %v", c.age, c.citizen, got, c.want)
		}
	}
}
