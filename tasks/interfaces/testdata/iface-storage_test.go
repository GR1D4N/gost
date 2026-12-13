package main

import "testing"

func TestTask(t *testing.T) {
	st := &MapStorage{data: map[string]string{}}
	st.Set("lang", "go")
	if got, ok := st.Get("lang"); !ok || got != "go" {
		t.Fatalf("Get(%q) = (%q, %v), ожидалось (%q, true)", "lang", got, ok, "go")
	}
	if _, ok := st.Get("missing"); ok {
		t.Fatal("Get для отсутствующего ключа должен вернуть false")
	}
	st.Set("lang", "rust")
	if got, _ := st.Get("lang"); got != "rust" {
		t.Fatalf("после перезаписи Get(%q) = %q, ожидалось %q", "lang", got, "rust")
	}
	var _ Storage = st
}
