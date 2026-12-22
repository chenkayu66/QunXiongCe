package rules

import "testing"

func TestDistrictLeaderMilitaryScopesAndParameters(t *testing.T) {
	cfg := DefaultMilitaryEfficiencyConfig()
	if cfg.PlayerAdd != 10 || cfg.PlayerMin != 80 || cfg.PlayerMax != 110 || cfg.AIAdd != 10 || cfg.AIMin != 80 || cfg.AIMax != 110 {
		t.Fatalf("military defaults %+v", cfg)
	}
	if got := DistrictLeaderMilitaryPct(true, true, false, 0, cfg); got != 80 {
		t.Fatalf("player low clamp %d", got)
	}
	if got := DistrictLeaderMilitaryPct(true, true, false, 90, cfg); got != 100 {
		t.Fatalf("player 90 %d", got)
	}
	if got := DistrictLeaderMilitaryPct(true, false, false, 100, cfg); got != 110 {
		t.Fatalf("AI default %d", got)
	}
	if got := DistrictLeaderMilitaryPct(true, true, true, 100, cfg); got != 100 {
		t.Fatalf("main disabled %d", got)
	}
	cfg.Main = true
	cfg.PlayerAdd, cfg.PlayerMin, cfg.PlayerMax = 20, 50, 130
	cfg.AIAdd, cfg.AIMin, cfg.AIMax = 0, 70, 95
	if got := DistrictLeaderMilitaryPct(true, true, true, 100, cfg); got != 120 {
		t.Fatalf("player custom main %d", got)
	}
	if got := DistrictLeaderMilitaryPct(true, false, false, 100, cfg); got != 95 {
		t.Fatalf("AI independent formula %d", got)
	}
	cfg.AI = false
	if got := DistrictLeaderMilitaryPct(true, false, false, 100, cfg); got != 100 {
		t.Fatalf("AI disabled %d", got)
	}
}
