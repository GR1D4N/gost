package main

import "testing"

func TestTask(t *testing.T) {
	if {{unknown}} != 0 || {{active}} != 1 || {{disabled}} != 2 {
		t.Fatalf("ожидались значения 0, 1, 2, получено %d, %d, %d",
			{{unknown}}, {{active}}, {{disabled}})
	}
}
