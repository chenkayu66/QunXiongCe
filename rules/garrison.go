package rules

import "errors"

// Attackers 由调用方识别敌对、有效且未被排除的部队。距离为六角格数。
// TreatyFloor 表示已确认 AR1 条件，含有效双向同盟和符合条件的委任范围。
type Attacker struct{ Distance, Troops int }
type Garrison struct {
	Stock, Native, Radius                      int
	LocalKnown, LocalInterception, TreatyFloor bool
	Attackers                                  []Attacker
}
type Budget struct{ Threat, Reserve, Effective, Available int }

// DefenseBudget 计算 MIL85 的本城预留。情报不完整时保留全部现有兵力。
// Effective 是扣去额外预留的数值。Available 已扣除全部预留。
func DefenseBudget(g Garrison) (Budget, error) {
	var b Budget
	if g.Stock < 0 || g.Stock > 2147483647 || g.Native < 0 || g.Radius < 0 || g.Radius > 48400 || len(g.Attackers) > 6000 {
		return b, errors.New("请检查兵力、守备需求、警戒半径和部队数")
	}
	if !g.LocalKnown {
		b.Threat = g.Stock
	} else {
		for _, a := range g.Attackers {
			if a.Distance < 0 || a.Distance > 48400 || a.Troops < 0 || a.Troops > 65535 {
				return Budget{}, errors.New("敌军距离或兵力不合法")
			}
			if a.Distance <= g.Radius {
				b.Threat = min(10000000, b.Threat+a.Troops)
			}
		}
	}
	native := min(10000000, g.Native)
	b.Reserve = max(native, b.Threat)
	if g.TreatyFloor && !g.LocalInterception {
		b.Reserve = max(12000, b.Reserve)
	}
	b.Effective = max(0, g.Stock-(b.Reserve-native))
	b.Available = max(0, g.Stock-b.Reserve)
	return b, nil
}

// ReliefFormation 取自 FD1。调用方先判断各阵形能否使用及当前得分。
// 返回 0 表示不选。分数相同时按原顺序保留最先遇到的候选。
func ReliefFormation(usable [6]bool, scores [6]int) int {
	best := 0
	for i, ok := range usable {
		if ok && (best == 0 || scores[i] > scores[best-1]) {
			best = i + 1
		}
	}
	return best
}
