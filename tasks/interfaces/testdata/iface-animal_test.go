package main

import "testing"

func TestTask(t *testing.T) {
	if got := MakeSound(Dog{}); got != "Woof!" {
		t.Fatalf("MakeSound(Dog{}) = %q, ожидалось %q", got, "Woof!")
	}
	if got := MakeSound(Cat{}); got != "Meow!" {
		t.Fatalf("MakeSound(Cat{}) = %q, ожидалось %q", got, "Meow!")
	}
}
