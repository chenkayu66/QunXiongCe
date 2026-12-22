package rules

import "testing"

func TestCritical142Chance(t *testing.T) {
	cases := []struct{ ability, pct, want int }{
		{97, 100, 970}, {57, 100, 570}, {97, 200, 1940},
		{97, 501, 4859}, {97, 900, 8730}, {97, 901, 8730}, {1000, 900, 10000}, {97, 0, 0}, {97, 500, 4850}, {1000, 500, 10000}, {0, 100, 0},
	}
	for _, tt := range cases {
		if got := Critical142Chance(tt.ability, tt.pct); got != tt.want {
			t.Errorf("chance(%d,%d)=%d want=%d", tt.ability, tt.pct, got, tt.want)
		}
	}
}
