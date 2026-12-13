package main

import "testing"

func TestTask(t *testing.T) {
	u := User{Name: "Ada", Age: 36}
	if u.Name != "Ada" {
		t.Fatalf("User.Name = %q, ожидалось %q", u.Name, "Ada")
	}
	if u.Age != 36 {
		t.Fatalf("User.Age = %d, ожидалось 36", u.Age)
	}
}
