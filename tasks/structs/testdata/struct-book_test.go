package main

import "testing"

func TestTask(t *testing.T) {
	old := Book{Title: "The Go Programming Language", Author: "Donovan", Year: 2015}
	if old.IsClassic() {
		t.Fatal("книга 2015 года не должна считаться классикой")
	}
	classic := Book{Title: "The C Programming Language", Author: "Kernighan", Year: 1940}
	if !classic.IsClassic() {
		t.Fatal("книга 1940 года должна считаться классикой")
	}
}
