package main

import "testing"

func TestTask(t *testing.T) {
	n, err := ParsePositive("42")
	if err != nil || n != 42 {
		t.Fatalf("ParsePositive(%q) = (%d, %v), ожидалось (42, nil)", "42", n, err)
	}
	if _, err := ParsePositive("0"); err == nil {
		t.Fatal("ParsePositive(\"0\") должна вернуть ошибку")
	}
	if _, err := ParsePositive("-5"); err == nil {
		t.Fatal("ParsePositive(\"-5\") должна вернуть ошибку")
	}
	if _, err := ParsePositive("abc"); err == nil {
		t.Fatal("ParsePositive(\"abc\") должна вернуть ошибку")
	}
}
