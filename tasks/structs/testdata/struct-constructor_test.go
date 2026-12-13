package main

import "testing"

func TestTask(t *testing.T) {
	u := NewUser("Grace", 45)
	if u.Name != "Grace" || u.Age != 45 {
		t.Fatalf("NewUser(%q, %d) = %+v", "Grace", 45, u)
	}
}
