package main

import "testing"

func TestTask(t *testing.T) {
	if got := CountAdds(1000); got != 1000 {
		t.Fatalf("CountAdds(1000) = %d", got)
	}
	if got := CountAdds(0); got != 0 {
		t.Fatalf("CountAdds(0) = %d", got)
	}
}
