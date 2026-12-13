package main

import "testing"

func TestTask(t *testing.T) {
	adders := MakeAdders(5)
	if len(adders) != 5 {
		t.Fatalf("MakeAdders(5) вернула %d функций", len(adders))
	}
	if got := adders[0](10); got != 10 {
		t.Fatalf("adders[0](10) = %d", got)
	}
	if got := adders[4](10); got != 14 {
		t.Fatalf("adders[4](10) = %d", got)
	}
}
