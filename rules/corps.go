package rules

// Corps efficiency is composed once for the player. AI retains its existing
// ability/organization formula and is exempt from city restrictions.
func CorpsCityLimitCI16(control int) int {
	if control <= 50 {
		return 8
	}
	if control >= 100 {
		return 13
	}
	return 8 + (control-50)/10
}

func CorpsCityPenaltyCI16(enabled, player bool, cities, control, minimum int) int {
	if !enabled || !player {
		return 0
	}
	limit := CorpsCityLimitCI16(control)
	if cities <= limit {
		return 0
	}
	if minimum < 0 {
		minimum = 0
	}
	if minimum > 100 {
		minimum = 100
	}
	p := (cities - limit) * 10
	if p > 100-minimum {
		p = 100 - minimum
	}
	return p
}

func CorpsEfficiencyBPCI16(player bool, base, bonus, penalty int) int {
	if !player {
		return base * (10000 + bonus) / 100
	}
	v := base*100 + bonus - penalty*100
	if v < 0 {
		return 0
	}
	return v
}

func CorpsControlCI16(pol, charm, intel int, weights [3]int) (int, bool) {
	total := 0
	for _, w := range weights {
		if w < 0 || w > 100 {
			return 0, false
		}
		total += w
	}
	if total == 0 || pol < 0 || charm < 0 || intel < 0 || pol > 500 || charm > 500 || intel > 500 {
		return 0, false
	}
	return (pol*weights[0] + charm*weights[1] + intel*weights[2]) / total, true
}
