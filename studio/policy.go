package main

import "qxc.local/community/rules"

// ACT1 的意向选择。调用者提供已判明的交战和距离，不虚构未知情报。
// 只给出候选阵形；是否学会、能否变阵及每旬频率仍由完整宿主决定。
func formation(fighting, army, fort, target bool, nearest int) int {
	if fighting {
		if army {
			return 1
		}
		if fort || target {
			return 5
		}
		return 1
	}
	if nearest < 0 {
		return 0
	}
	if nearest <= 10 {
		return 2
	}
	return 7
}

// DL3 拒绝记录的单向冷却。调用者负责选出提议方对应的记录。
func cooldown(from, to, recorded int, valid bool, then, now uint32) uint32 {
	force := func(i int) bool { return i > 0 && i <= 51 && (i < 46 || i > 50) }
	if !valid || !force(from) || !force(to) || from == to || recorded != to || now < then || now-then >= 180 {
		return 0
	}
	return 180 - (now - then)
}

type example struct {
	Fight, Army, Fort, Target                                          bool
	Distance, Ability, Control, Cities, Rank, Current, Total, Capacity int
	Days                                                               uint32
}

func preview(d savedDefaults, x example) map[string]int {
	crit := 0
	if d.CriticalEnabled {
		crit = rules.Critical142Chance(x.Ability, d.CriticalRatePct)
	}
	rank := d.RecruitRank
	rank.Enabled = rank.Enabled && rank.Player
	return map[string]int{
		"阵形编号":        formation(x.Fight, x.Army, x.Fort, x.Target, x.Distance),
		"拒绝冷却剩余天数":    int(cooldown(1, 2, 2, true, 0, x.Days)),
		"战法暴击率（万分数）":  crit,
		"直辖城数上限":      rules.CorpsCityLimitCI16(x.Control),
		"玩家超限扣减（百分点）": rules.CorpsCityPenaltyCI16(d.DirectControlPenalty, true, x.Cities, x.Control, d.DirectControlMinPct),
		"玩家部队征兵上界":    recruitRankJRC1Boundary(x.Capacity, uint64(x.Current), uint64(x.Total), x.Rank, rank),
	}
}
