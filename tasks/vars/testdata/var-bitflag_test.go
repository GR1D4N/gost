package main

import "testing"

func TestTask(t *testing.T) {
	if !HasPerm(PermRead|PermExec, PermExec) {
		t.Fatal("PermExec должен быть установлен")
	}
	if HasPerm(PermRead|PermExec, PermWrite) {
		t.Fatal("PermWrite не должен быть установлен")
	}
	if !HasPerm(PermRead|PermWrite, PermRead) {
		t.Fatal("PermRead должен быть установлен")
	}
}
