package rules

import (
	"errors"
	"sort"
)

func forceID(i int) bool { return i > 0 && i <= 51 && (i < 46 || i > 50) }

// RefusalDays 是 DL3 的单向拒绝记忆，记录仅属于指定的提议方。
func RefusalDays(from, to, recorded int, valid bool, then, now uint32) uint32 {
	if !valid || !forceID(from) || !forceID(to) || from == to || recorded != to || now < then || now-then >= 180 {
		return 0
	}
	return 180 - (now - then)
}

type Force struct{ ID, Cities int }
type Refusal struct {
	Target int
	Day    uint32
}
type Alliance struct {
	Forces               []Force
	From, To             int
	FromPlayer, ToPlayer bool
	Day                  uint32
	LastRefusal          *Refusal
	ImperialDays         uint32
	CommonEnemy          bool
	BaseChance           int
}
type AllianceResult struct {
	First, Second                              int
	Block                                      string
	Days                                       uint32
	Penalty, AcceptChance, ProposeChance, Roll int
	Propose                                    bool
}

// Repeated preflight checks for the same ordered pair on one day share a draw.
// The calculation is the unsigned arithmetic in DL3 willingness().
func willingness(day uint32, a, b int) int {
	x := day*0x9e3779b9 + uint32(a)*0x85ebca6b + uint32(b)*0xc2b2ae35 + 0xd13d13
	x ^= x >> 16
	x *= 0x7feb352d
	x ^= x >> 15
	x *= 0x846ca68b
	x ^= x >> 16
	return int(x % 100)
}

// EvaluateAlliance 只处理结盟提议。城市数来自已核实的有效势力清单。
// 玩家亲自决定的环节保留原值。Roll=-1 表示无须进行电脑提议抽取。
func EvaluateAlliance(a Alliance) (AllianceResult, error) {
	r := AllianceResult{Roll: -1}
	if len(a.Forces) < 2 || len(a.Forces) > 51 || a.From == a.To || a.FromPlayer && a.ToPlayer || a.BaseChance < 0 || a.BaseChance > 100 {
		return r, errors.New("请检查结盟双方、势力清单和基础概率")
	}
	cities := map[int]int{}
	total := 0
	for _, f := range a.Forces {
		if !forceID(f.ID) || cities[f.ID] > 0 || f.Cities < 1 || f.Cities > 51 {
			return r, errors.New("势力编号无效、重复或城数不符")
		}
		cities[f.ID] = f.Cities
		total += f.Cities
	}
	if total > 51 || cities[a.From] == 0 || cities[a.To] == 0 {
		return r, errors.New("双方应在清单中，所有势力城数合计不能超过 51")
	}
	order := append([]Force(nil), a.Forces...)
	sort.Slice(order, func(i, j int) bool {
		x, y := order[i], order[j]
		if x.Cities != y.Cities {
			return x.Cities > y.Cities
		}
		return x.ID < y.ID
	})
	r.First, r.Second = order[0].ID, order[1].ID
	if a.ToPlayer && !a.FromPlayer {
		if a.ImperialDays > 0 {
			r.Block = "天子限制"
			r.Days = a.ImperialDays
			return r, nil
		}
		if last := a.LastRefusal; last != nil {
			r.Days = RefusalDays(a.From, a.To, last.Target, true, last.Day, a.Day)
			if r.Days > 0 {
				r.Block = "拒绝冷却"
				return r, nil
			}
		}
	}
	if cities[r.First] >= 5 && (a.From == r.First || a.To == r.First) {
		other := a.From
		if a.From == r.First {
			other = a.To
		}
		if other == r.Second {
			r.Block = "前两强不能结盟"
			return r, nil
		}
		r.Penalty = 20
		switch {
		case cities[r.First] >= 3*cities[other]:
			r.Penalty += 25
		case cities[r.First] >= 2*cities[other]:
			r.Penalty += 15
		}
		if a.CommonEnemy {
			r.Penalty -= 10
		}
	}
	r.AcceptChance = a.BaseChance
	if !a.ToPlayer {
		r.AcceptChance = max(0, r.AcceptChance-r.Penalty)
	}
	r.ProposeChance = 100
	r.Propose = true
	if !a.FromPlayer && r.Penalty > 0 {
		r.ProposeChance -= r.Penalty
		r.Roll = willingness(a.Day, a.From, a.To)
		r.Propose = r.Roll < r.ProposeChance
	}
	return r, nil
}
