package rules

// DistrictEfficiencyConfig is shared by military and governance efficiency.
// Player and AI use independent formulas. Disabled scopes stay neutral at 100%;
// no game identity/state is rewritten.
type DistrictEfficiencyConfig struct {
	DirectEnabled bool
	DirectMin     int
	Enabled       bool
	Player        bool
	AI            bool
	Main          bool

	PlayerAdd int
	PlayerMin int
	PlayerMax int
	AIAdd     int
	AIMin     int
	AIMax     int
}

func DefaultMilitaryEfficiencyConfig() DistrictEfficiencyConfig {
	return DistrictEfficiencyConfig{
		DirectEnabled: true, DirectMin: 50, Enabled: true, Player: true, AI: true, Main: false,
		PlayerAdd: 10, PlayerMin: 80, PlayerMax: 110,
		AIAdd: 10, AIMin: 80, AIMax: 110,
	}
}

func DefaultGovernanceEfficiencyConfig() DistrictEfficiencyConfig {
	return DistrictEfficiencyConfig{
		DirectEnabled: true, DirectMin: 50, Enabled: true, Player: true, AI: true, Main: false,
		PlayerAdd: 10, PlayerMin: 60, PlayerMax: 110,
		AIAdd: 10, AIMin: 60, AIMax: 110,
	}
}

func DistrictEfficiencyPct(validLeader, isPlayer, isMain bool, ability int, c DistrictEfficiencyConfig) int {
	if !c.Enabled || !validLeader {
		return 100
	}
	add, minPct, maxPct := c.AIAdd, c.AIMin, c.AIMax
	if isPlayer {
		if !c.Player {
			return 100
		}
		add, minPct, maxPct = c.PlayerAdd, c.PlayerMin, c.PlayerMax
	} else if !c.AI {
		return 100
	}
	if isMain && !c.Main {
		return 100
	}
	v := ability + add
	if v < minPct {
		return minPct
	}
	if v > maxPct {
		return maxPct
	}
	return v
}
