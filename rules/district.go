package rules

func DistrictLeaderEfficiencyPct(ability, add, minPct, maxPct int) int {
	v := ability + add
	if v < minPct {
		return minPct
	}
	if v > maxPct {
		return maxPct
	}
	return v
}

func DistrictLeaderGovernancePct(validLeader, isPlayer, isMain bool, politics int, cfg DistrictEfficiencyConfig) int {
	return DistrictEfficiencyPct(validLeader, isPlayer, isMain, politics, cfg)
}

func DistrictLeaderMilitaryPct(validLeader, isPlayer, isMain bool, leadership int, cfg DistrictEfficiencyConfig) int {
	return DistrictEfficiencyPct(validLeader, isPlayer, isMain, leadership, cfg)
}
