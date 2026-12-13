package main

import (
	"encoding/json"
	"testing"
)

func TestTask(t *testing.T) {
	data, err := json.Marshal(Product{Name: "Go", Price: 10})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"name":"Go","price":10}` {
		t.Fatalf("json = %s", data)
	}
}
