package main

import "testing"

func TestLowerBound(t *testing.T) {
	a := make([]int, 99)
	for i, _ := range a {
		a[i] = i
	}
	pi := lowerBoundFunc(a, func(v int) bool {
		return v < 67
	})
	if pi != 67 {
		t.Fatal("got ", pi)
	}
}
