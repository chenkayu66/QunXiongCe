package rules

import "testing"

func TestDistrictLeaderEfficiencyClampParameterized(t *testing.T) {
	cases := []struct{ ability, add, min, max, want int }{
		{0, 10, 60, 110, 60}, {40, 10, 60, 110, 60}, {70, 10, 60, 110, 80}, {100, 10, 60, 110, 110},
		{70, 20, 50, 150, 90}, {150, 0, 0, 300, 150},
	}
	for _, tc := range cases {
		if got := DistrictLeaderEfficiencyPct(tc.ability, tc.add, tc.min, tc.max); got != tc.want {
			t.Fatalf("%+v got=%d", tc, got)
		}
	}
}

func TestDistrictEfficiencyScopesAndIndependentFormulas(t *testing.T) {
	cfg := DefaultGovernanceEfficiencyConfig()
	if cfg.PlayerAdd != 10 || cfg.PlayerMin != 60 || cfg.PlayerMax != 110 || cfg.AIAdd != 10 || cfg.AIMin != 60 || cfg.AIMax != 110 {
		t.Fatalf("governance defaults %+v", cfg)
	}
	if got := DistrictLeaderGovernancePct(true, true, false, 90, cfg); got != 100 {
		t.Fatalf("player delegated got %d", got)
	}
	if got := DistrictLeaderGovernancePct(true, false, false, 100, cfg); got != 110 {
		t.Fatalf("AI delegated got %d", got)
	}
	cfg.PlayerAdd, cfg.PlayerMin, cfg.PlayerMax = 25, 50, 140
	cfg.AIAdd, cfg.AIMin, cfg.AIMax = 0, 70, 90
	if got := DistrictLeaderGovernancePct(true, true, false, 80, cfg); got != 105 {
		t.Fatalf("player independent formula got %d", got)
	}
	if got := DistrictLeaderGovernancePct(true, false, false, 100, cfg); got != 90 {
		t.Fatalf("AI independent formula got %d", got)
	}
	if got := DistrictLeaderGovernancePct(true, true, true, 100, cfg); got != 100 {
		t.Fatalf("main disabled got %d", got)
	}
	cfg.Main = true
	if got := DistrictLeaderGovernancePct(true, true, true, 100, cfg); got != 125 {
		t.Fatalf("main enabled player formula got %d", got)
	}
	cfg.Player = false
	if got := DistrictLeaderGovernancePct(true, true, false, 100, cfg); got != 100 {
		t.Fatalf("player scope disabled got %d", got)
	}
	cfg.Enabled = false
	if got := DistrictLeaderGovernancePct(true, false, false, 100, cfg); got != 100 {
		t.Fatalf("master disabled got %d", got)
	}
}
