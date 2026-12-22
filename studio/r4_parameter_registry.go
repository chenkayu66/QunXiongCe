// 群雄策 3.17 R4 · 选自 source/Engine/parameter_registry.go，仅保留离线声明。
package main

import "encoding/json"
import "sync"
import "fmt"
import "reflect"
import "sort"
import "strings"

type parameterRegistryDefinition struct {
	ID              string      `json:"id"`
	Label           string      `json:"label"`
	Category        string      `json:"category"`
	Section         string      `json:"section"`
	Type            string      `json:"type"`
	Default         interface{} `json:"default"`
	Min             *int        `json:"min,omitempty"`
	Max             *int        `json:"max,omitempty"`
	Unit            string      `json:"unit,omitempty"`
	ApplyMode       string      `json:"apply_mode"`
	RestartRequired bool        `json:"restart_required"`
	Description     string      `json:"description,omitempty"`
	Owner           string      `json:"owner"`
	SourceVersion   string      `json:"source_version"`

	SavedField string `json:"-"`
}

type parameterRegistryItem struct {
	parameterRegistryDefinition
	Current           interface{} `json:"current"`
	RuntimeCurrent    *int        `json:"runtime_current,omitempty"`
	RuntimeStatus     string      `json:"runtime_status,omitempty"`
	RuntimeObservedMS int64       `json:"runtime_observed_ms,omitempty"`
}

func registryIntPtr(v int) *int { return &v }

func parameterRegistryPoliticalSection(group string) string {
	switch group {
	case "基础离心":
		return "地方政治 · 基础离心"
	case "任用不满":
		return "地方政治 · 任用不满"
	case "继承危机":
		return "继承与名分 · 继承危机"
	case "成事能力":
		return "地方政治 · 成事能力"
	case "政治资本":
		return "地方政治 · 政治资本"
	case "控制力":
		return "地方政治 · 控制力"
	case "势力规模":
		return "地方政治 · 势力规模"
	case "拥立竞争":
		return "继承与名分 · 拥立竞争"
	case "宗室号召":
		return "继承与名分 · 宗室号召"
	case "武将/城市响应":
		return "响应与跟随 · 武将/城市响应"
	case "共事履历":
		return "人物关系 · 共事履历"
	case "成局条件":
		return "地方政治 · 成局条件"
	case "全局发生率":
		return "地方政治 · 全局发生率"
	default:
		return "地方政治"
	}
}

func parameterRegistryPoliticalPublic(spec politicalRuleSpec) bool {

	switch spec.Group {
	case 7:
		switch spec.ID {
		case "force.role.governor.city_threshold1",
			"force.role.governor.city_threshold2",
			"force.role.governor.city_threshold3",
			"force.role.governor.pct2",
			"force.role.governor.pct3",
			"force.role.governor.pct4":
			return false
		}
	case 8:
		switch spec.ID {
		case "enthrone.current.strong_desire_min",
			"enthrone.4b.succession_probability.p1",
			"enthrone.4b.succession_probability.p2",
			"enthrone.4b.succession_probability.p3",
			"enthrone.4b.succession_probability.p4",
			"enthrone.4b.succession_probability.p5",
			"enthrone.4b.succession_probability.p6",
			"enthrone.4b.royal_pool.top_weight_pct",
			"enthrone.4b.succession_royal_competition.core_add",
			"enthrone.4b.succession_royal_competition.near_add",
			"enthrone.4b.succession_royal_competition.ordinary_add",
			"enthrone.4b.succession_royal_competition.distant_add",
			"enthrone.current.desire_min",
			"enthrone.current.score.desire_weight",
			"enthrone.current.score.capability_weight",
			"enthrone.current.score.merit_weight",
			"enthrone.current.score.momentum_divisor",
			"enthrone.current.relation.like_actor_add",
			"enthrone.current.relation.strong_actor_add",
			"enthrone.current.affinity.baseline",
			"enthrone.current.affinity.divisor",
			"enthrone.current.affinity.max_add",
			"enthrone.current.score.lead_margin":
			return false
		}
	case 9:
		geo := strings.HasPrefix(spec.ID, "clan_legitimacy.person_follow_geo.")
		if (spec.Index < 160 || spec.Index > 177) && !geo {
			return false
		}
	case 10:
		if strings.HasPrefix(spec.Label, "Legacy兼容｜") {
			return false
		}
	}
	return true
}

var registryMetadataR2 = sync.OnceValues(func() ([]parameterRegistryDefinition, map[string]int) {
	defs := buildRegistryDefinitionsR2()
	byID := make(map[string]int, len(defs))
	for i := range defs {
		if _, found := byID[defs[i].ID]; !found {
			byID[defs[i].ID] = i
		}
	}
	return defs, byID
})

func parameterRegistryPhase1Definitions() []parameterRegistryDefinition {
	defs, _ := registryMetadataR2()
	return defs
}

func buildRegistryDefinitionsR2() []parameterRegistryDefinition {

	defs := append([]parameterRegistryDefinition(nil), parameterRegistryPhase12SavedDefinitions()...)
	defs = append(defs, parameterRegistryPhase14ExtraDefinitions()...)
	filtered := defs[:0]
	for _, def := range defs {
		if !cohortLegacyParameter74(def.ID) {
			filtered = append(filtered, def)
		}
	}
	defs = filtered
	defs = append(defs, rulerChildrenDefinitions58()...)
	defs = append(defs, coopSupplyDefinitions70()...)
	defs = append(defs, gatePolicy86Definitions()...)
	defs = append(defs, commanderAura102Definitions()...)
	defs = append(defs, allianceExpiry126Definitions()...)
	defs = append(defs, abilityGrowth134Definitions()...)
	defs = append(defs, ageDefinitionsAA1()...)
	defs = append(defs, difficulty136Definitions()...)
	defs = append(defs, captureIntelDefinitionsCI1()...)
	defs = append(defs, awayWorkDefinitionsAW1()...)
	defs = append(defs, firePopulationDefinitionsP2()...)
	defs = append(defs, siege137Definitions()...)
	defs = append(defs, emergencyDefinitionsFD1()...)
	defs = append(defs, fieldReward144Definitions()...)
	defs = append(defs, recruitRankJRC1Definitions()...)
	defs = append(defs, critical142Definitions()...)
	defs = append(defs, duelProbabilityDefinitionsAP1()...)
	defs = append(defs, delegatedDefinitionsDC2()...)
	defs = append(defs, mainStaffDefinitionsPS2()...)

	cityNames := []string{"小城", "中城", "大城", "巨城"}
	cityKeys := []string{"small", "medium", "large", "giant"}
	for i := 0; i < 4; i++ {
		defs = append(defs,
			parameterRegistryDefinition{ID: "settings.city.cap.money." + cityKeys[i], Label: cityNames[i] + "金钱上限", Category: "内政", Section: "城市容量", Type: "int", Default: CITY_CAP_ORIGINAL_MONEY[i], Min: registryIntPtr(CITY_CAP_MIN_EFFECTIVE), Max: registryIntPtr(CITY_CAP_MAX_EFFECTIVE), ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "v44", SavedField: fmt.Sprintf("CityCapMoney[%d]", i)},
			parameterRegistryDefinition{ID: "settings.city.cap.food." + cityKeys[i], Label: cityNames[i] + "兵粮上限", Category: "内政", Section: "城市容量", Type: "int", Default: CITY_CAP_ORIGINAL_FOOD[i], Min: registryIntPtr(CITY_CAP_MIN_EFFECTIVE), Max: registryIntPtr(CITY_CAP_MAX_EFFECTIVE), ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "v44", SavedField: fmt.Sprintf("CityCapFood[%d]", i)},
			parameterRegistryDefinition{ID: "settings.city.cap.troops." + cityKeys[i], Label: cityNames[i] + "兵力上限", Category: "内政", Section: "城市容量", Type: "int", Default: CITY_CAP_ORIGINAL_TROOPS[i], Min: registryIntPtr(CITY_CAP_MIN_EFFECTIVE), Max: registryIntPtr(CITY_CAP_MAX_EFFECTIVE), ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "v44", SavedField: fmt.Sprintf("CityCapTroops[%d]", i)},
		)
	}

	schema, err := getPoliticalRuleSchema()
	if err == nil {
		for _, spec := range schema.Rules {
			if !spec.Active || !parameterRegistryPoliticalPublic(spec) {
				continue
			}
			defs = append(defs, parameterRegistryPoliticalDefinition(spec))
		}
	}
	return defs
}

func parameterRegistryPoliticalDefinition(spec politicalRuleSpec) parameterRegistryDefinition {
	d := parameterRegistryDefinition{
		ID: spec.ID, Label: spec.Label, Category: "人事", Section: parameterRegistryPoliticalSection(spec.GroupName),
		Type: "int", Default: spec.Default, Min: registryIntPtr(spec.Min), Max: registryIntPtr(spec.Max), Unit: spec.Unit,
		ApplyMode: "next_cycle", Description: spec.Note, Owner: "PoliticalRuleConfig", SourceVersion: fmt.Sprintf("v%d", politicalRuleConfigVersion),
	}
	if spec.ID == controlCurve82ID {
		d.ApplyMode = "fixed"
	}
	return d
}

func cohortLegacyParameter74(id string) bool {
	if strings.HasPrefix(id, "settings.cohort.month.") || strings.HasPrefix(id, "settings.cohort.weight.") || strings.HasPrefix(id, "settings.cohort.stability.") {
		return true
	}
	return (strings.HasPrefix(id, "settings.cohort.military_bonus_pct.") || strings.HasPrefix(id, "settings.cohort.governance_bonus_pct.")) && !strings.HasSuffix(id, ".4")
}

func parameterRegistrySavedFieldValue(root reflect.Value, field string) (reflect.Value, error) {
	cur := root
	for _, part := range strings.Split(field, ".") {
		name := part
		idx := -1
		if open := strings.IndexByte(part, '['); open >= 0 && strings.HasSuffix(part, "]") {
			name = part[:open]
			var parsed int
			if _, e := fmt.Sscanf(part[open+1:len(part)-1], "%d", &parsed); e != nil {
				return reflect.Value{}, fmt.Errorf("Registry数组字段格式非法：%s", field)
			}
			idx = parsed
		}
		if cur.Kind() == reflect.Ptr {
			if cur.IsNil() {
				return reflect.Value{}, fmt.Errorf("Registry字段为空：%s", field)
			}
			cur = cur.Elem()
		}
		if cur.Kind() != reflect.Struct {
			return reflect.Value{}, fmt.Errorf("Registry字段路径不是结构体：%s", field)
		}
		f := cur.FieldByName(name)
		if !f.IsValid() {
			return reflect.Value{}, fmt.Errorf("Registry字段不存在：%s", field)
		}
		if idx >= 0 {
			if (f.Kind() != reflect.Array && f.Kind() != reflect.Slice) || idx >= f.Len() {
				return reflect.Value{}, fmt.Errorf("Registry数组字段越界：%s", field)
			}
			f = f.Index(idx)
		}
		cur = f
	}
	return cur, nil
}

func parameterRegistrySavedValue(d savedDefaults, field string) (interface{}, error) {
	f, err := parameterRegistrySavedFieldValue(reflect.ValueOf(d), field)
	if err != nil {
		return nil, err
	}
	switch f.Kind() {
	case reflect.Bool:
		return f.Bool(), nil
	case reflect.Int:
		return int(f.Int()), nil
	default:
		return nil, fmt.Errorf("Registry字段类型不支持：%s", field)
	}
}

func registryValueForR2(d savedDefaults, def parameterRegistryDefinition) (interface{}, error) {
	id := def.ID
	if id == "settings.train.target" {
		return 95, nil
	}
	if def.Owner == "savedDefaults" && def.SavedField != "" {
		return parameterRegistrySavedValue(d, def.SavedField)
	}
	if def.Owner == "PoliticalRuleConfig" {
		return politicalRuleValue(d.PoliticalRules, id), nil
	}
	return nil, fmt.Errorf("参数Owner不受支持：%s", def.Owner)
}

func parameterRegistryList(d savedDefaults) ([]parameterRegistryItem, error) {
	defs := parameterRegistryPhase1Definitions()
	out := make([]parameterRegistryItem, 0, len(defs))
	for _, def := range defs {
		v, err := registryValueForR2(d, def)
		if err != nil {
			return nil, err
		}
		out = append(out, parameterRegistryItem{parameterRegistryDefinition: def, Current: v})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Category != out[j].Category {
			return out[i].Category < out[j].Category
		}
		if out[i].Section != out[j].Section {
			return out[i].Section < out[j].Section
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func parameterRegistryDecodeValue(def parameterRegistryDefinition, raw json.RawMessage) (interface{}, error) {
	switch def.Type {
	case "bool":
		var v bool
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("%s要求布尔值", def.Label)
		}
		return v, nil
	case "int":
		var v int
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("%s要求整数", def.Label)
		}
		if def.Min != nil && v < *def.Min {
			return nil, fmt.Errorf("%s不能低于%d%s", def.Label, *def.Min, def.Unit)
		}
		if def.Max != nil && v > *def.Max {
			return nil, fmt.Errorf("%s不能高于%d%s", def.Label, *def.Max, def.Unit)
		}
		return v, nil
	default:
		return nil, fmt.Errorf("不支持的参数类型：%s", def.Type)
	}
}

func parameterRegistrySetSavedField(d *savedDefaults, field string, v interface{}) error {
	if d == nil {
		return fmt.Errorf("参数配置为空")
	}
	rv := reflect.ValueOf(d)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return fmt.Errorf("参数配置不可写")
	}
	f, err := parameterRegistrySavedFieldValue(rv.Elem(), field)
	if err != nil {
		return err
	}
	if !f.CanSet() {
		return fmt.Errorf("Registry字段不可写：%s", field)
	}
	switch f.Kind() {
	case reflect.Bool:
		x, ok := v.(bool)
		if !ok {
			return fmt.Errorf("Registry字段%s要求bool", field)
		}
		f.SetBool(x)
	case reflect.Int:
		x, ok := v.(int)
		if !ok {
			return fmt.Errorf("Registry字段%s要求int", field)
		}
		f.SetInt(int64(x))
	default:
		return fmt.Errorf("Registry字段类型不可写：%s", field)
	}
	return nil
}
