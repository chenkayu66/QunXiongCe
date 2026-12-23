package rules

import "testing"

func TestAgePeopleAA2Keys(t *testing.T) {
	for _, tc := range []struct{ id, stat, age, raw, want int }{
		{557, 0, 22, 95, 95}, {557, 0, 25, 95, 96}, {557, 1, 20, 95, 95}, {557, 3, 25, 95, 91},
		{379, 0, 30, 95, 96}, {379, 2, 30, 95, 97}, {379, 3, 30, 95, 93},
		{344, 0, 35, 95, 91}, {344, 2, 35, 95, 97}, {344, 0, 55, 95, 95}, {344, 0, 60, 95, 96},
		{440, 0, 25, 95, 90}, {440, 2, 25, 95, 95}, {440, 3, 30, 95, 95}, {440, 0, 45, 95, 95}, {440, 0, 50, 95, 96},
		{95, 2, 25, 95, 97}, {828, 2, 30, 95, 97}, {902, 0, 40, 95, 96}, {988, 2, 25, 95, 90},
		{720, 0, 50, 95, 95}, {203, 0, 40, 95, 95}, {271, 1, 65, 95, 92}, {271, 1, 75, 95, 87},
		{596, 1, 65, 95, 89}, {596, 1, 75, 95, 83}, {557, 1, 65, 95, 85},
		{557, 0, 25, 96, 97}, {557, 0, 25, 100, 100}, {440, 4, 50, 95, 95},
	} {
		if got := agePersonValueAA2(tc.raw, tc.stat, 220, 221-tc.age, 2, 0, 0, tc.id, 0, 0); got != tc.want {
			t.Fatalf("profile %+v got %d", tc, got)
		}
	}
	for _, tc := range []struct{ mode, submode uint32 }{{2, 0}, {2, 1}, {3, 0}, {4, 0}} {
		if got := agePersonValueAA2(95, 0, 220, 175, 2, 0, 0, 557, tc.mode, tc.submode); got != 95 {
			t.Fatal("ageless/unknown mode changed ability", tc, got)
		}
	}
	if got := agePersonValueAA2(95, 0, 220, 175, 2, 0x400, 0, 557, 0, 0); got != 95 {
		t.Fatal("native ageless person changed ability", got)
	}
}
