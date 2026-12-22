package rules

// Returns basis points, with 10000 equal to 100%.
func Critical142Chance(ability, pct int) int {
	if pct <= 0 || ability <= 0 {
		return 0
	}
	if pct > 900 {
		pct = 900
	}
	if ability > 1000 {
		ability = 1000
	}
	chance := (ability * pct) / 10
	if chance > 10000 {
		return 10000
	}
	return chance
}
