package rules

import (
	"errors"
	"sort"
)

// Officer 只接收已由调用方确认在城、归属正确且可任用的候选人。
// 使用通用年龄曲线时可填未列入专属曲线的编号。Merit 为本次比较的实际功绩。
type Officer struct {
	ID                                                  int
	Leadership, Strength, Intelligence, Politics, Charm int
	Merit                                               int
	RecruitTrait, TrainingTrait                         bool
	Areas, Extra                                        int
}

// AgeStats 按 R4 的 AA1/AA2 曲线计算普通有年龄武将的能力副本。
// 已知无年龄模式、特殊不成长和未成年例外时由调用方传 disabled=true。
func AgeStats(p Officer, year, born int, disabled bool) Officer {
	if !disabled {
		for stat, v := range []*int{&p.Leadership, &p.Strength, &p.Intelligence, &p.Politics} {
			*v = agePersonValueAA2(*v, stat, year, born, 2, 0, 0, p.ID, 0, 0)
		}
	}
	return p
}
func (p Officer) ability(i int) int {
	return [5]int{p.Leadership, p.Strength, p.Intelligence, p.Politics, p.Charm}[i]
}
func checkOfficers(candidates []Officer) error {
	seen := map[int]bool{}
	if len(candidates) > 6000 {
		return errors.New("候选人数过多")
	}
	for _, p := range candidates {
		if p.ID < 1 || p.ID > 6000 || seen[p.ID] {
			return errors.New("武将编号必须在 1 至 6000 之间且不能重复")
		}
		seen[p.ID] = true
		if p.Merit < -32768 || p.Merit > 32767 || p.Areas < 0 || p.Areas > 500 || p.Extra < 0 || p.Extra >= 500 {
			return errors.New("功绩、已负责区域数或额外名额超出范围")
		}
		for i := 0; i < 5; i++ {
			if x := p.ability(i); x < 0 || x > 255 {
				return errors.New("五项能力应在 0 至 255 之间")
			}
		}
	}
	return nil
}

type OfficeMode int

const (
	Overall OfficeMode = iota
	Military
	Civil
	LeadershipMerit
	PoliticsMerit
)

type OfficeRank struct {
	ID            int
	Score         int64
	MilitaryClass bool
}

// RankOfficers 取自 P27/MR1 计分与 TO1 同分规则。最高功绩以本次传入的名单计算。
// 任命资格、官职免疫和君主身份须由宿主提前处理，特殊身份排序不在这五种模式内。
func RankOfficers(candidates []Officer, mode OfficeMode) ([]OfficeRank, error) {
	if mode < Overall || mode > PoliticsMerit {
		return nil, errors.New("未知官职排序方式")
	}
	if e := checkOfficers(candidates); e != nil {
		return nil, e
	}
	scale := 1
	for _, p := range candidates {
		scale = max(scale, p.Merit)
	}
	d := int64(scale)
	ranked := make([]OfficeRank, 0, len(candidates))
	for _, p := range candidates {
		merit := int64(max(0, p.Merit))
		l, w, i, g := int64(min(100, p.Leadership)), int64(min(100, p.Strength)), int64(min(100, p.Intelligence)), int64(min(100, p.Politics))
		m := 5500*merit + (30*l+15*i)*d
		c := 6000*merit + (30*g+10*i)*d
		score := [...]int64{max(m, c), m, c, 6500*merit + 35*l*d, 6500*merit + 35*g*d}[mode]
		ranked = append(ranked, OfficeRank{p.ID, score, l+w > 140 || l+i > 160})
	}
	sort.Slice(ranked, func(i, j int) bool {
		a, b := ranked[i], ranked[j]
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		return a.ID < b.ID
	})
	return ranked, nil
}

// StaffCity 为同一时点的快照。现职 ID 非零表示已经过宿主有效性检查，
// 无效现职请填 0。空缺内政位按 RP2 排序，不模拟原委派修复和行动力扣除。
type StaffCity struct {
	Capacity, Troops, RecruitID, TrainingID, RecruitAbility int
}
type StaffChoice struct {
	Recruit, Training, Domestic int
	Demand                      bool
}
type preference struct {
	id, score   int
	trait, idle bool
}

func (a preference) beats(b preference) bool {
	if b.id == 0 {
		return true
	}
	if a.trait != b.trait {
		return a.trait
	}
	if a.idle != b.idle {
		return a.idle
	}
	if a.score != b.score {
		return a.score > b.score
	}
	return a.id < b.id
}

// Staff 先排募兵，再排训练，最后为一个空缺区域选择内政官。
// 仅返回建议。军职现任有效时，只有相应个性可以替换无个性的现任。
func Staff(c StaffCity, candidates []Officer) (StaffChoice, error) {
	var out StaffChoice
	if err := checkOfficers(candidates); err != nil {
		return out, err
	}
	if c.Capacity < 0 || c.Capacity > 2147483647 || c.Troops < 0 || c.Troops > 4294967295 || c.RecruitAbility < 0 || c.RecruitAbility > 4 {
		return out, errors.New("请检查城市兵力、容量和募兵使用的能力编号")
	}
	byID := map[int]Officer{}
	for _, p := range candidates {
		byID[p.ID] = p
	}
	if (c.RecruitID != 0 && byID[c.RecruitID].ID == 0) || (c.TrainingID != 0 && byID[c.TrainingID].ID == 0) || (c.RecruitID != 0 && c.RecruitID == c.TrainingID) {
		return out, errors.New("现任募兵官、训练官应在候选名单内且互不相同")
	}
	out.Demand = c.Capacity-c.Troops > 10000
	if out.Demand {
		var best preference
		for _, p := range candidates {
			a := preference{p.ID, p.ability(c.RecruitAbility), p.RecruitTrait, p.Areas == 0 && p.ID != c.TrainingID}
			if a.beats(best) {
				best = a
			}
		}
		out.Recruit = best.id
		if c.RecruitID != 0 && (byID[c.RecruitID].RecruitTrait || !best.trait) {
			out.Recruit = c.RecruitID
		}
	}
	var train, domestic preference
	for _, p := range candidates {
		if p.ID == out.Recruit {
			continue
		}
		a := preference{p.ID, p.Leadership, p.TrainingTrait, p.Areas == 0 && p.ID != c.TrainingID}
		if a.beats(train) {
			train = a
		}
	}
	out.Training = train.id
	if c.TrainingID != 0 && c.TrainingID != out.Recruit && (byID[c.TrainingID].TrainingTrait || !train.trait) {
		out.Training = c.TrainingID
	}
	for _, p := range candidates {
		if p.ID == out.Recruit || p.ID == out.Training || p.Areas >= p.Extra+1 {
			continue
		}
		a := preference{p.ID, p.Politics, false, p.Areas == 0}
		if a.beats(domestic) {
			domestic = a
		}
	}
	out.Domestic = domestic.id
	return out, nil
}
