package rules

import "testing"

func TestCorpsCI16LimitAndScope(t *testing.T) {
	for _, tc := range []struct{ control, limit int }{{-1, 8}, {0, 8}, {49, 8}, {50, 8}, {59, 8}, {60, 9}, {69, 9}, {70, 10}, {79, 10}, {80, 11}, {89, 11}, {90, 12}, {99, 12}, {100, 13}, {101, 13}, {150, 13}, {500, 13}} {
		if got := CorpsCityLimitCI16(tc.control); got != tc.limit {
			t.Fatal(tc, got)
		}
		for _, cities := range []int{0, tc.limit, tc.limit + 1, tc.limit + 2, 51} {
			want := 0
			if cities > tc.limit {
				want = (cities - tc.limit) * 10
			}
			if want > 50 {
				want = 50
			}
			if got := CorpsCityPenaltyCI16(true, true, cities, tc.control, 50); got != want {
				t.Fatal(tc, cities, got, want)
			}
			if CorpsCityPenaltyCI16(true, false, cities, tc.control, 50) != 0 || CorpsCityPenaltyCI16(false, true, cities, tc.control, 50) != 0 {
				t.Fatal("scope leak")
			}
		}
	}
}

func TestCorpsCI16SingleAdditiveResult(t *testing.T) {
	if got := CorpsEfficiencyBPCI16(true, 80, 1000, 10); got != 8000 {
		t.Fatal(got)
	}
	if got := CorpsEfficiencyBPCI16(true, 120, 123, 20); got != 10123 {
		t.Fatal(got)
	}
	if got := CorpsEfficiencyBPCI16(true, 0, 123, 10); got != 0 {
		t.Fatal("negative efficiency", got)
	}
	if got := CorpsEfficiencyBPCI16(false, 80, 1000, 50); got != 8800 {
		t.Fatal("AI legacy formula", got)
	}
}

func TestCorpsCI16UsesAppliedControlWeights(t *testing.T) {
	for _, tc := range []struct {
		w    [3]int
		want int
	}{{[3]int{40, 30, 30}, 97}, {[3]int{0, 100, 0}, 94}, {[3]int{0, 0, 100}, 96}} {
		if got, ok := CorpsControlCI16(100, 94, 96, tc.w); !ok || got != tc.want {
			t.Fatal(tc, got, ok)
		}
	}
	for _, w := range [][3]int{{0, 0, 0}, {101, 0, 0}, {-1, 40, 61}} {
		if _, ok := CorpsControlCI16(80, 80, 80, w); ok {
			t.Fatal(w)
		}
	}
}
