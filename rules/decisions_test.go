package rules

import (
	"reflect"
	"testing"
)

func TestDL3Ranks(t *testing.T) {
	x := Alliance{Forces: []Force{{3, 5}, {2, 5}, {4, 2}, {1, 5}}, From: 2, To: 1, BaseChance: 68}
	got, err := EvaluateAlliance(x)
	if err != nil || got.First != 1 || got.Second != 2 || got.Block != "前两强不能结盟" || got.Propose || x.Forces[0].ID != 3 {
		t.Fatal(got, err)
	}
	x.From = 3
	got, _ = EvaluateAlliance(x)
	if got.Penalty != 20 || got.AcceptChance != 48 || got.ProposeChance != 80 {
		t.Fatal(got)
	}
	x.From = 4
	x.CommonEnemy = true
	got, _ = EvaluateAlliance(x)
	if got.Penalty != 25 || got.AcceptChance != 43 || got.ProposeChance != 75 {
		t.Fatal(got)
	}
	x.Forces[3].Cities = 6
	x.ToPlayer = true
	got, _ = EvaluateAlliance(x)
	if got.Penalty != 35 || got.AcceptChance != 68 || got.ProposeChance != 65 || got.Propose != (got.Roll < 65) {
		t.Fatal(got)
	}
	second, _ := EvaluateAlliance(x)
	if got != second {
		t.Fatal("同日重复试算不应重抽")
	}
	x.ToPlayer = false
	x.FromPlayer = true
	x.BaseChance = 5
	got, _ = EvaluateAlliance(x)
	if got.Roll != -1 || got.ProposeChance != 100 || got.AcceptChance != 0 || !got.Propose {
		t.Fatal(got)
	}
}
func TestDL3Memory(t *testing.T) {
	x := Alliance{Forces: []Force{{1, 4}, {51, 4}}, From: 1, To: 51, ToPlayer: true, LastRefusal: &Refusal{Target: 51, Day: 25}, Day: 204}
	got, e := EvaluateAlliance(x)
	if e != nil || got.Days != 1 || got.Block != "拒绝冷却" {
		t.Fatal(got, e)
	}
	x.Day = 205
	got, _ = EvaluateAlliance(x)
	if !got.Propose || got.Block != "" {
		t.Fatal(got)
	}
	x.Day = 25
	x.ImperialDays = 7
	got, _ = EvaluateAlliance(x)
	if got.Days != 7 || got.Block != "天子限制" {
		t.Fatal(got)
	}
	x.ToPlayer = false
	got, _ = EvaluateAlliance(x)
	if !got.Propose || got.Block != "" {
		t.Fatal(got)
	}
	for _, id := range []int{0, 46, 47, 48, 49, 50, 52, 1} {
		x.Forces[1].ID = id
		if _, e := EvaluateAlliance(x); e == nil {
			t.Fatal(id)
		}
	}
	if RefusalDays(51, 1, 51, true, 25, 26) != 0 || RefusalDays(1, 51, 51, true, 25, 24) != 0 {
		t.Fatal("方向或时间倒退")
	}
}
func TestR4Appointments(t *testing.T) {
	list := []Officer{
		{ID: 2, Leadership: 100, Strength: 40, Intelligence: 60, Politics: 10, Merit: 20},
		{ID: 1, Leadership: 100, Strength: 41, Intelligence: 60, Politics: 10, Merit: 20},
		{ID: 3, Leadership: 1, Politics: 200, Intelligence: 80, Merit: 30},
	}
	before := append([]Officer(nil), list...)
	for mode, want := range []int64{20*5500 + 3900*30, 20*5500 + 3900*30, 20*6000 + 900*30, 20*6500 + 3500*30, 20*6500 + 350*30} {
		got, e := RankOfficers(list, OfficeMode(mode))
		if e != nil {
			t.Fatal(e)
		}
		ids := []int{}
		for _, r := range got {
			if r.ID == 3 {
				continue
			}
			ids = append(ids, r.ID)
			if r.Score != want || r.MilitaryClass != (r.ID == 1) {
				t.Fatal(mode, r, want)
			}
		}
		if !reflect.DeepEqual(ids, []int{1, 2}) {
			t.Fatal(got)
		}
	}
	if !reflect.DeepEqual(before, list) {
		t.Fatal("不应改写输入")
	}
	got, _ := RankOfficers([]Officer{{ID: 1, Leadership: 25, Merit: -99}}, Overall)
	if got[0].Score != 750 {
		t.Fatal(got)
	}
	if _, e := RankOfficers([]Officer{list[0], list[0]}, Overall); e == nil {
		t.Fatal("重复编号")
	}
}
func TestStaffVacancies(t *testing.T) {
	people := []Officer{
		{ID: 8, Leadership: 99, Politics: 100, Strength: 100},
		{ID: 5, RecruitTrait: true, Areas: 1, Extra: 1, Strength: 4},
		{ID: 9, TrainingTrait: true, Leadership: 10},
		{ID: 3, Politics: 88},
	}
	city := StaffCity{Capacity: 30000, Troops: 19999, RecruitAbility: 1}
	got, e := Staff(city, people)
	if e != nil || got != (StaffChoice{5, 9, 8, true}) {
		t.Fatal(got, e)
	}
	city.Troops = 20000
	got, _ = Staff(city, people)
	if got != (StaffChoice{0, 9, 8, false}) {
		t.Fatal(got)
	}
	city.Troops--
	city.RecruitID = 8
	city.TrainingID = 9
	got, _ = Staff(city, people)
	if got.Recruit != 5 || got.Training != 9 {
		t.Fatal(got)
	}
	people[0].RecruitTrait = true
	got, _ = Staff(city, people)
	if got != (StaffChoice{8, 9, 3, true}) {
		t.Fatal(got)
	}
	people[3].Areas = 1
	people[1].Extra = 0
	got, _ = Staff(city, people)
	if got.Domestic != 0 {
		t.Fatal(got)
	}
	empty, e := Staff(StaffCity{}, nil)
	if e != nil || empty != (StaffChoice{}) {
		t.Fatal(empty, e)
	}
	city.TrainingID = 8
	if _, e := Staff(city, people); e == nil {
		t.Fatal("军职重复")
	}
}
func TestGarrisonMIL85(t *testing.T) {
	x := Garrison{Stock: 20000, Native: 3000, LocalKnown: true, Radius: 5, Attackers: []Attacker{{5, 8000}, {6, 4000}, {3, 1000}}}
	b, e := DefenseBudget(x)
	if e != nil || b != (Budget{9000, 9000, 14000, 11000}) {
		t.Fatal(b, e)
	}
	x.TreatyFloor = true
	b, _ = DefenseBudget(x)
	if b != (Budget{9000, 12000, 11000, 8000}) {
		t.Fatal(b)
	}
	x.LocalInterception = true
	b, _ = DefenseBudget(x)
	if b.Reserve != 9000 {
		t.Fatal(b)
	}
	x.LocalKnown = false
	b, _ = DefenseBudget(x)
	if b.Available != 0 || b.Effective != 3000 {
		t.Fatal(b)
	}
	x.LocalKnown = true
	x.Attackers = make([]Attacker, 200)
	for i := range x.Attackers {
		x.Attackers[i] = Attacker{Distance: 1, Troops: 65535}
	}
	b, _ = DefenseBudget(x)
	if b.Threat != 10000000 || b.Available != 0 {
		t.Fatal(b)
	}
	x.Attackers[0].Distance = -1
	if _, e := DefenseBudget(x); e == nil {
		t.Fatal("无效距离")
	}
	if ReliefFormation([6]bool{false, true, true}, [6]int{20, -10, -10}) != 2 || ReliefFormation([6]bool{}, [6]int{}) != 0 {
		t.Fatal("不可用项或同分处理错误")
	}
}
func TestAgeProfiles(t *testing.T) {
	if len(agePeopleAA2) != 12 {
		t.Fatal(len(agePeopleAA2))
	}
	for id, curves := range agePeopleAA2 {
		for _, points := range curves {
			for i := 1; i < len(points); i++ {
				if points[i].age <= points[i-1].age {
					t.Fatal(id)
				}
			}
		}
		p := Officer{ID: id, Leadership: 95, Strength: 1, Intelligence: 100, Politics: 95, Charm: 42}
		for age := 1; age <= 150; age++ {
			a := AgeStats(p, 220, 221-age, false)
			if a.Charm != 42 || a.Strength < 1 || a.Intelligence > 100 || AgeStats(p, 220, 221-age, true) != p {
				t.Fatal(age, a)
			}
		}
	}
}
