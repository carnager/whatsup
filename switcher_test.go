package main

import "testing"

func TestMatchScore(t *testing.T) {
	for _, c := range []struct {
		name, q string
		want    int
	}{
		{"Bike club", "bi", 0},
		{"Bike club", "cl", 1},
		{"Work: platform", "plat", 1},
		{"Climbing gym", "mbi", 2},
		{"Bike club", "bkc", 3},
		{"Bike club", "xyz", -1},
		{"Bike club", "lk", -1},
	} {
		if got := matchScore(c.name, c.q); got != c.want {
			t.Errorf("matchScore(%q, %q) = %d, want %d", c.name, c.q, got, c.want)
		}
	}
}
