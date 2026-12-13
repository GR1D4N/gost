package main

import "testing"

func TestTask(t *testing.T) {
	p := Person{FirstName: "Ada", LastName: "Lovelace"}
	if got := p.FullName(); got != "Ada Lovelace" {
		t.Fatalf("FullName() = %q, ожидалось %q", got, "Ada Lovelace")
	}
}
