package colonize

import "testing"

func TestMaxPlanetsFor(t *testing.T) {
	cases := []struct{ tech, want int }{
		{0, 1}, {1, 2}, {3, 4}, {8, 9}, {20, 9},
	}
	for _, c := range cases {
		if got := MaxPlanetsFor(c.tech); got != c.want {
			t.Fatalf("MaxPlanetsFor(%d) = %d, want %d", c.tech, got, c.want)
		}
	}
}

func TestPositionAllowed(t *testing.T) {
	cases := []struct {
		position, tech int
		want           bool
	}{
		{1, 7, false},
		{1, 8, true},
		{15, 8, true},
		{2, 5, false},
		{2, 6, true},
		{14, 6, true},
		{3, 4, true},
		{13, 3, false},
		{8, 1, true},
		{8, 0, false},
	}
	for _, c := range cases {
		if got := PositionAllowed(c.position, c.tech); got != c.want {
			t.Fatalf("PositionAllowed(%d, %d) = %v, want %v", c.position, c.tech, got, c.want)
		}
	}
}
