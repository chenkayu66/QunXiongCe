// 群雄策 3.17 R4 · 选自 source/Engine/political_rule_config.go，仅保留离线声明。
package main

import "encoding/json"
import _ "embed"
import "sync"
import "fmt"
import "strings"

const politicalRuleConfigVersion = 20

//go:embed politics.json
var politicalRuleSchemaJSON []byte

type politicalRuleGroup struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type politicalRuleSpec struct {
	Index                int    `json:"index"`
	CName                string `json:"c_name"`
	ID                   string `json:"id"`
	Group                int    `json:"group"`
	GroupName            string `json:"group_name"`
	Label                string `json:"label"`
	Default              int    `json:"default"`
	Min                  int    `json:"min"`
	Max                  int    `json:"max"`
	Unit                 string `json:"unit"`
	Core                 bool   `json:"core"`
	Active               bool   `json:"active"`
	Frozen               bool   `json:"frozen"`
	Apply                string `json:"apply"`
	SerializationVersion int    `json:"serialization_version"`
	Migration            string `json:"migration"`
	Note                 string `json:"note"`
}

type politicalRuleSchema struct {
	Schema  string `json:"schema"`
	Version int    `json:"version"`

	Groups []politicalRuleGroup `json:"groups"`
	Rules  []politicalRuleSpec  `json:"rules"`
}

type PoliticalRuleConfig struct {
	Version int            `json:"version"`
	Values  map[string]int `json:"values"`
}

var politicalRuleSchemaOnce sync.Once

var politicalRuleSchemaData politicalRuleSchema

var politicalRuleSchemaErr error

func getPoliticalRuleSchema() (politicalRuleSchema, error) {
	politicalRuleSchemaOnce.Do(func() {
		if e := json.Unmarshal(politicalRuleSchemaJSON, &politicalRuleSchemaData); e != nil {
			politicalRuleSchemaErr = fmt.Errorf("PoliticalRuleConfig架构读取失败：%v", e)
			return
		}
		s := politicalRuleSchemaData
		if s.Schema != "CKYai.PoliticalRuleConfig" || s.Version != politicalRuleConfigVersion {
			politicalRuleSchemaErr = fmt.Errorf("PoliticalRuleConfig架构版本不匹配")
			return
		}
		if len(s.Groups) != 13 || len(s.Rules) == 0 {
			politicalRuleSchemaErr = fmt.Errorf("PoliticalRuleConfig架构容量异常")
			return
		}
		ids := make(map[string]bool, len(s.Rules))
		for i, r := range s.Rules {
			if r.Index != i || r.ID == "" || r.CName == "" || r.Group < 1 || r.Group > 13 || r.Min > r.Default || r.Default > r.Max || r.Min < -32768 || r.Max > 32767 {
				politicalRuleSchemaErr = fmt.Errorf("PoliticalRuleConfig第%d项定义非法", i)
				return
			}
			if ids[r.ID] {
				politicalRuleSchemaErr = fmt.Errorf("PoliticalRuleConfig重复稳定ID：%s", r.ID)
				return
			}
			ids[r.ID] = true
		}
	})
	return politicalRuleSchemaData, politicalRuleSchemaErr
}

func defaultPoliticalRuleConfig() PoliticalRuleConfig {
	s, e := getPoliticalRuleSchema()
	if e != nil {
		return PoliticalRuleConfig{Version: politicalRuleConfigVersion, Values: map[string]int{}}
	}
	v := make(map[string]int, len(s.Rules))
	for _, r := range s.Rules {
		v[r.ID] = r.Default
	}
	return PoliticalRuleConfig{Version: politicalRuleConfigVersion, Values: v}
}

func clonePoliticalRuleConfig(c PoliticalRuleConfig) PoliticalRuleConfig {
	out := PoliticalRuleConfig{Version: c.Version, Values: make(map[string]int, len(c.Values))}
	for k, v := range c.Values {
		out.Values[k] = v
	}
	return out
}

func politicalRuleSpecByID(id string) (politicalRuleSpec, bool) {
	s, e := getPoliticalRuleSchema()
	if e != nil {
		return politicalRuleSpec{}, false
	}
	for _, r := range s.Rules {
		if r.ID == id {
			return r, true
		}
	}
	return politicalRuleSpec{}, false
}

func politicalRuleValue(c PoliticalRuleConfig, id string) int {
	if id == controlCurve82ID {
		return 1
	}
	if v, ok := c.Values[id]; ok {
		return v
	}
	if r, ok := politicalRuleSpecByID(id); ok {
		return r.Default
	}
	return 0
}

func politicalRuleSetValue(c *PoliticalRuleConfig, id string, value int) error {
	if c == nil {
		return fmt.Errorf("PoliticalRuleConfig为空")
	}
	r, ok := politicalRuleSpecByID(id)
	if !ok {
		return fmt.Errorf("未知政治参数：%s", id)
	}
	if value < r.Min || value > r.Max {
		return fmt.Errorf("%s必须在%d～%d之间", r.Label, r.Min, r.Max)
	}
	if c.Values == nil {
		c.Values = make(map[string]int)
	}
	c.Version = politicalRuleConfigVersion
	c.Values[id] = value
	return nil
}

func clampPoliticalRuleValue(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func politicalRuleLegacyValue(values map[string]int, id string, legacyDefault int) int {
	if values != nil {
		if v, ok := values[id]; ok {
			return v
		}
	}
	return legacyDefault
}

func politicalRuleSetMigratedValue(values map[string]int, id string, value int) bool {
	if old, ok := values[id]; ok && old == value {
		return false
	}
	values[id] = value
	return true
}

func migrateBaseTriggerThresholdsV6(values map[string]int) bool {
	ids := []string{
		"trigger.base.threshold1", "trigger.base.threshold2", "trigger.base.threshold3", "trigger.base.threshold4",
		"trigger.base.threshold5", "trigger.base.threshold6", "trigger.base.threshold7",
	}
	defs := []int{40, 50, 60, 70, 80, 90, 100}
	t := make([]int, len(ids))
	untouched := true
	for i, id := range ids {
		t[i] = politicalRuleLegacyValue(values, id, defs[i])
		if t[i] != defs[i] {
			untouched = false
		}
	}
	changed := false
	set := func(id string, v int) {
		if politicalRuleSetMigratedValue(values, id, v) {
			changed = true
		}
	}
	if untouched {
		set("trigger.base.threshold85", 85)
		set("trigger.base.threshold95", 95)
		return changed
	}
	lowValid := t[0] < t[1] && t[1] < t[2] && t[2] < t[3]
	highValid := t[3] < t[4] && t[4] < t[5] && t[5] < t[6]
	if lowValid && highValid && t[5]-t[4] >= 2 && t[6]-t[5] >= 2 {
		set("trigger.base.threshold85", t[4]+(t[5]-t[4])/2)
		set("trigger.base.threshold95", t[5]+(t[6]-t[5])/2)
		return changed
	}
	if lowValid && t[3] <= 95 {
		lower := t[3] + 1
		e := clampPoliticalRuleValue(t[6], lower+4, 100)
		c := clampPoliticalRuleValue(t[5], lower+2, e-2)
		a := clampPoliticalRuleValue(t[4], lower, c-2)
		b := a + (c-a)/2
		d := c + (e-c)/2
		if a < b && b < c && c < d && d < e {
			set("trigger.base.threshold5", a)
			set("trigger.base.threshold85", b)
			set("trigger.base.threshold6", c)
			set("trigger.base.threshold95", d)
			set("trigger.base.threshold7", e)
			return changed
		}
	}
	canonical := map[string]int{
		"trigger.base.threshold1": 40, "trigger.base.threshold2": 50, "trigger.base.threshold3": 60,
		"trigger.base.threshold4": 70, "trigger.base.threshold5": 80, "trigger.base.threshold85": 85,
		"trigger.base.threshold6": 90, "trigger.base.threshold95": 95, "trigger.base.threshold7": 100,
	}
	for id, v := range canonical {
		set(id, v)
	}
	return changed
}

func migratePoliticalRuleConfig(in PoliticalRuleConfig) (PoliticalRuleConfig, bool, error) {
	s, e := getPoliticalRuleSchema()
	if e != nil {
		return PoliticalRuleConfig{}, false, e
	}
	if in.Version < 0 || in.Version > politicalRuleConfigVersion {
		return PoliticalRuleConfig{}, false, fmt.Errorf("PoliticalRuleConfig版本不支持：%d", in.Version)
	}
	if in.Version == 0 && len(in.Values) == 0 {
		return defaultPoliticalRuleConfig(), true, nil
	}
	oldVersion := in.Version
	changed := oldVersion != politicalRuleConfigVersion || in.Values == nil
	out := clonePoliticalRuleConfig(in)
	if out.Values == nil {
		out.Values = make(map[string]int, len(s.Rules))
	}

	if oldVersion < 3 {
		legacyDefaults := map[string][2]int{
			"enthrone.4b.accept.min_desire": {50, 25},
			"enthrone.4b.accept.mid_min":    {65, 40},
			"enthrone.4b.accept.low_mod":    {-10, -20},
			"enthrone.4b.accept.mid_mod":    {0, -8},
			"enthrone.4b.accept.high_mod":   {5, 10},
		}
		for id, pair := range legacyDefaults {
			if v, ok := out.Values[id]; ok && v == pair[0] {
				out.Values[id] = pair[1]
				changed = true
			}
		}
	}

	if oldVersion < 5 {
		legacySuccessionDefaults := map[string][2]int{
			"succession.ordinary.add1":           {2, 5},
			"succession.ordinary.add2":           {5, 10},
			"succession.ordinary.add3":           {10, 15},
			"succession.ordinary.add4":           {15, 20},
			"succession.ordinary.add5":           {20, 25},
			"succession.ordinary.action1_pct":    {120, 150},
			"succession.ordinary.action2_pct":    {110, 125},
			"succession.nonrelative.enabled":     {0, 1},
			"succession.nonrelative.desire_add":  {0, 8},
			"succession.nonrelative.action_pct":  {100, 130},
			"succession.nonrelative.window_days": {0, 240},
		}
		for id, pair := range legacySuccessionDefaults {
			if v, ok := out.Values[id]; ok && v == pair[0] {
				out.Values[id] = pair[1]
				changed = true
			}
		}
	}

	if oldVersion < 6 {
		advance := map[string][2]int{
			"trigger.base.bp5":                  {70, 100},
			"trigger.base.bp8":                  {250, 4500},
			"capital.action.base_pct":           {70, 50},
			"capital.action.divisor":            {2, 1},
			"control.factor.pct1":               {130, 160},
			"control.factor.pct2":               {120, 140},
			"control.factor.pct3":               {110, 120},
			"control.factor.pct4":               {100, 100},
			"control.factor.pct5":               {90, 80},
			"control.factor.pct6":               {80, 65},
			"control.factor.pct7":               {70, 50},
			"force.action.pre_global_cap_bp":    {1200, 3000},
			"succession.ordinary.action1_pct":   {150, 100},
			"succession.ordinary.action2_pct":   {125, 100},
			"succession.nonrelative.action_pct": {130, 100},
		}
		for id, pair := range advance {
			if v, ok := out.Values[id]; ok && v == pair[0] && v != pair[1] {
				out.Values[id] = pair[1]
				changed = true
			}
		}

		old80to89 := politicalRuleLegacyValue(out.Values, "trigger.base.bp6", 120)
		if old80to89 == 120 {
			if politicalRuleSetMigratedValue(out.Values, "trigger.base.bp6", 400) {
				changed = true
			}
			if politicalRuleSetMigratedValue(out.Values, "trigger.base.bp85_89", 800) {
				changed = true
			}
		} else {
			if politicalRuleSetMigratedValue(out.Values, "trigger.base.bp85_89", old80to89) {
				changed = true
			}
		}
		old90to99 := politicalRuleLegacyValue(out.Values, "trigger.base.bp7", 180)
		if old90to99 == 180 {
			if politicalRuleSetMigratedValue(out.Values, "trigger.base.bp7", 1800) {
				changed = true
			}
			if politicalRuleSetMigratedValue(out.Values, "trigger.base.bp95_99", 3000) {
				changed = true
			}
		} else {
			if politicalRuleSetMigratedValue(out.Values, "trigger.base.bp95_99", old90to99) {
				changed = true
			}
		}
		if migrateBaseTriggerThresholdsV6(out.Values) {
			changed = true
		}

		g1 := politicalRuleLegacyValue(out.Values, "force.role.governor.pct1", 100)
		g2 := politicalRuleLegacyValue(out.Values, "force.role.governor.pct2", 90)
		g3 := politicalRuleLegacyValue(out.Values, "force.role.governor.pct3", 80)
		g4 := politicalRuleLegacyValue(out.Values, "force.role.governor.pct4", 70)
		if g1 == 100 && g2 == 90 && g3 == 80 && g4 == 70 {
			for _, id := range []string{"force.role.governor.pct1", "force.role.governor.pct2", "force.role.governor.pct3", "force.role.governor.pct4"} {
				if politicalRuleSetMigratedValue(out.Values, id, 100) {
					changed = true
				}
			}
		}

	}

	if oldVersion < 10 {
		if v, ok := out.Values["response.city.4f.cross_district_min_probability"]; ok && v == 55 {
			out.Values["response.city.4f.cross_district_min_probability"] = 30
			changed = true
		}
	}

	if politicalRuleSetMigratedValue(out.Values, "response.city.4f.cross_district_min_probability", 0) {
		changed = true
	}

	if oldVersion < 14 {
		for id, pair := range map[string][2]int{
			"grievance.feudal_reduction.enabled": {0, 1},
			"grievance.district.add1":            {4, 10}, "grievance.district.add2": {9, 22},
			"grievance.district.add3": {15, 35}, "grievance.combine.final_max": {24, 45},
		} {
			if v, ok := out.Values[id]; ok && v == pair[0] {
				out.Values[id] = pair[1]
				changed = true
			}
		}
	}

	if oldVersion < 15 && out.Values["global.independence_rate_pct"] == 100 {
		out.Values["global.independence_rate_pct"] = 40
		changed = true
	}
	if migrateRebellionRate28(&out) {
		changed = true
	}

	if oldVersion < 17 {
		a := clampPoliticalRuleValue(politicalRuleLegacyValue(out.Values, "enthrone.4b.weight.capital", 15), 0, 100)
		b := clampPoliticalRuleValue(politicalRuleLegacyValue(out.Values, "enthrone.4b.weight.power", 15), 0, 100)
		out.Values["enthrone.4b.weight.capital"] = a + b
		changed = true
	}

	if oldVersion < 18 {
		ids := []string{"prestige", "momentum", "capital", "capability", "group_support", "acceptance"}
		before := []int{20, 10, 30, 10, 25, 5}
		after := []int{15, 5, 20, 20, 35, 5}
		legacy := oldVersion >= 17 ||
			(politicalRuleLegacyValue(in.Values, "enthrone.4b.weight.capital", 15) == 15 &&
				politicalRuleLegacyValue(in.Values, "enthrone.4b.weight.power", 15) == 15)
		for i, id := range ids {
			v := politicalRuleLegacyValue(out.Values, "enthrone.4b.weight."+id, before[i])
			if v != before[i] {
				legacy = false
				break
			}
		}
		if legacy {
			for i, id := range ids {
				out.Values["enthrone.4b.weight."+id] = after[i]
			}
			changed = true
		}
	}
	if migrateControlCurve82(&out) {
		changed = true
	}

	if oldVersion < 20 {
		for _, id := range []string{"clan_legitimacy.desire_floor1", "clan_legitimacy.desire_floor2", "clan_legitimacy.desire_floor3", "clan_legitimacy.desire_floor4"} {
			if v, ok := out.Values[id]; !ok || v == 0 {
				if spec, ok := politicalRuleSpecByID(id); ok && politicalRuleSetMigratedValue(out.Values, id, spec.Default) {
					changed = true
				}
			}
		}
	}

	out.Version = politicalRuleConfigVersion
	for _, r := range s.Rules {
		v, ok := out.Values[r.ID]
		if !ok {
			out.Values[r.ID] = r.Default
			changed = true
			continue
		}
		n := clampPoliticalRuleValue(v, r.Min, r.Max)
		if n != v {
			out.Values[r.ID] = n
			changed = true
		}
	}
	if e := validatePoliticalRuleConfig(out); e != nil {
		return PoliticalRuleConfig{}, changed, e
	}
	return out, changed, nil
}

func politicalRuleStrictAscending(c PoliticalRuleConfig, ids ...string) bool {
	if len(ids) < 2 {
		return true
	}
	prev := politicalRuleValue(c, ids[0])
	for _, id := range ids[1:] {
		v := politicalRuleValue(c, id)
		if v <= prev {
			return false
		}
		prev = v
	}
	return true
}

func politicalRuleNonDecreasing(c PoliticalRuleConfig, ids ...string) bool {
	if len(ids) < 2 {
		return true
	}
	prev := politicalRuleValue(c, ids[0])
	for _, id := range ids[1:] {
		v := politicalRuleValue(c, id)
		if v < prev {
			return false
		}
		prev = v
	}
	return true
}

func validatePoliticalRuleConfig(c PoliticalRuleConfig) error {
	if c.Version != politicalRuleConfigVersion {
		return fmt.Errorf("PoliticalRuleConfig版本不支持：%d", c.Version)
	}
	s, e := getPoliticalRuleSchema()
	if e != nil {
		return e
	}
	for _, r := range s.Rules {
		v, ok := c.Values[r.ID]
		if !ok {
			return fmt.Errorf("PoliticalRuleConfig缺少参数：%s", r.ID)
		}
		if v < r.Min || v > r.Max {
			return fmt.Errorf("%s必须在%d～%d之间", r.Label, r.Min, r.Max)
		}
	}
	if politicalRuleValue(c, "desire.worldline.min") > politicalRuleValue(c, "desire.worldline.max") ||
		politicalRuleValue(c, "desire.inherent.min") > politicalRuleValue(c, "desire.inherent.max") ||
		politicalRuleValue(c, "desire.clamp.min") > politicalRuleValue(c, "desire.clamp.max") ||
		politicalRuleValue(c, "capital.clamp.min") > politicalRuleValue(c, "capital.clamp.max") ||
		politicalRuleValue(c, "response.person.clamp_min") > politicalRuleValue(c, "response.person.clamp_max") ||
		politicalRuleValue(c, "response.city.clamp_min") > politicalRuleValue(c, "response.city.clamp_max") ||
		politicalRuleValue(c, "response.person.4f.clamp_min") > politicalRuleValue(c, "response.person.4f.clamp_max") ||
		politicalRuleValue(c, "response.city.4f.clamp_min") > politicalRuleValue(c, "response.city.4f.clamp_max") ||
		politicalRuleValue(c, "route.clamp.min") > politicalRuleValue(c, "route.clamp.max") ||
		politicalRuleValue(c, "capital.action.min_pct") > politicalRuleValue(c, "capital.action.max_pct") {
		return fmt.Errorf("PoliticalRuleConfig存在下限高于上限")
	}
	ascendingSets := [][]string{
		{"grievance.city.threshold1_pct", "grievance.city.threshold2_pct", "grievance.city.threshold3_pct"},
		{"grievance.district.threshold1_pct", "grievance.district.threshold2_pct", "grievance.district.threshold3_pct"},
		{"succession.ordinary.threshold1", "succession.ordinary.threshold2", "succession.ordinary.threshold3", "succession.ordinary.threshold4"},
		{"capability.factor.threshold1", "capability.factor.threshold2", "capability.factor.threshold3", "capability.factor.threshold4"},
		{"capital.prestige.threshold1_pct", "capital.prestige.threshold2_pct", "capital.prestige.threshold3_pct"},
		{"capital.momentum.threshold1_pct", "capital.momentum.threshold2_pct", "capital.momentum.threshold3_pct"},
		{"capital.local_city.threshold1_pct", "capital.local_city.threshold2_pct", "capital.local_city.threshold3_pct", "capital.local_city.threshold4_pct"},
		{"control.factor.threshold1", "control.factor.threshold2", "control.factor.threshold3", "control.factor.threshold4", "control.factor.threshold5", "control.factor.threshold6"},
		{"trigger.base.threshold1", "trigger.base.threshold2", "trigger.base.threshold3", "trigger.base.threshold4", "trigger.base.threshold5", "trigger.base.threshold85", "trigger.base.threshold6", "trigger.base.threshold95", "trigger.base.threshold7"},
		{"force.size.threshold1_pct", "force.size.threshold2_pct", "force.size.threshold3_pct", "force.size.threshold4_pct"},
		{"response.city.local_threshold1_pct", "response.city.local_threshold2_pct", "response.city.local_threshold3_pct"},
		{"cowork.threshold1_months", "cowork.threshold2_months", "cowork.threshold3_months", "cowork.threshold4_months"},
		{"enthrone.4b.accept.min_desire", "enthrone.4b.accept.mid_min", "enthrone.4b.accept.normal_min", "enthrone.4b.accept.positive_min", "enthrone.4b.accept.high_positive_min"},
		{"enthrone.4b.advantage.threshold1", "enthrone.4b.advantage.threshold2", "enthrone.4b.advantage.threshold3", "enthrone.4b.advantage.threshold4"},
		{"enthrone.4b.succession_royal_accept.threshold1", "enthrone.4b.succession_royal_accept.threshold2", "enthrone.4b.succession_royal_accept.threshold3"},
		{"route.capability.low_threshold", "route.capability.high_threshold"},
	}
	for _, ids := range ascendingSets {
		if !politicalRuleStrictAscending(c, ids...) {
			return fmt.Errorf("参数分档必须严格递增：%s", strings.Join(ids, " / "))
		}
	}
	if !politicalRuleNonDecreasing(c,
		"grievance.office.gap1_add", "grievance.office.gap2_add", "grievance.office.gap3_add",
		"grievance.office.gap4_add", "grievance.office.gap5plus_add") {
		return fmt.Errorf("官职名位不满必须随档差非递减")
	}
	if politicalRuleValue(c, "succession.ordinary.window1_days") > politicalRuleValue(c, "succession.ordinary.window2_days") {
		return fmt.Errorf("普通继承前段窗口不能大于总窗口")
	}
	capWeight := politicalRuleValue(c, "capability.weight.lead") + politicalRuleValue(c, "capability.weight.intel") + politicalRuleValue(c, "capability.weight.politics") + politicalRuleValue(c, "capability.weight.charisma") + politicalRuleValue(c, "capability.weight.martial")
	ctrlWeight := politicalRuleValue(c, "control.weight.politics") + politicalRuleValue(c, "control.weight.charisma") + politicalRuleValue(c, "control.weight.intel")
	if capWeight <= 0 || ctrlWeight <= 0 {
		return fmt.Errorf("成事能力/控制力权重合计必须大于0")
	}
	if politicalRuleValue(c, "cowork.month_cap") < politicalRuleValue(c, "cowork.threshold4_months") {
		return fmt.Errorf("共事累计上限不能低于最高分档")
	}
	return nil
}
