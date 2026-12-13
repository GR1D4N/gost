package main

import "testing"

func TestTask(t *testing.T) {
	m := map[string]int{"a": 1, "zero": 0}
	if !HasKey(m, "zero") {
		t.Fatal("HasKey должно вернуть true для существующего ключа с нулевым значением")
	}
	if !HasKey(m, "a") {
		t.Fatal("HasKey должно вернуть true для существующего ключа")
	}
	if HasKey(m, "missing") {
		t.Fatal("HasKey должно вернуть false для отсутствующего ключа")
	}
	if HasKey(nil, "a") {
		t.Fatal("HasKey(nil, ...) должно вернуть false")
	}
}
