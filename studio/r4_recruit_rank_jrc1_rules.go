// 群雄策 3.17 R4 · 选自 source/Engine/recruit_rank_jrc1_rules.go，仅保留离线声明。
package main

import "encoding/json"
import "fmt"

type recruitRankJRC1Config struct {
	Enabled   bool    `json:"enabled"`
	Player    bool    `json:"player"`
	AI        bool    `json:"ai"`
	LimitsWan [10]int `json:"limits_wan"`
}

func defaultRecruitRankJRC1() recruitRankJRC1Config {
	return recruitRankJRC1Config{true, true, true, [10]int{100, 90, 85, 80, 70, 60, 40, 30, 15, 100}}
}

func (c *recruitRankJRC1Config) UnmarshalJSON(b []byte) error {
	type plain recruitRankJRC1Config
	d := plain(defaultRecruitRankJRC1())
	if e := json.Unmarshal(b, &d); e != nil {
		return e
	}
	*c = recruitRankJRC1Config(d)
	return nil
}

func (c recruitRankJRC1Config) validate() error {
	for _, v := range c.LimitsWan {
		if v < 0 || v > 1000 {
			return fmt.Errorf("爵位兵额必须为0～1000万")
		}
	}
	return nil
}

func recruitRankJRC1Boundary(native int, current, total uint64, rank int, c recruitRankJRC1Config) int {
	if !c.Enabled {
		return native
	}
	boundary := current
	if rank >= 1 && rank <= 10 {
		limit := uint64(c.LimitsWan[rank-1]) * 10000
		if total < limit {
			boundary += limit - total
		}
	}
	if native >= 0 && boundary < uint64(native) {
		return int(boundary)
	}
	return native
}

func recruitRankJRC1Definitions() []parameterRegistryDefinition {
	d := defaultRecruitRankJRC1()
	var out []parameterRegistryDefinition
	add := func(id, label, field string, v interface{}) {
		x := parameterRegistryDefinition{ID: "settings.recruit.rank." + id, Label: label, Category: "军事", Section: "势力征兵上限", Default: v, Owner: "savedDefaults", SavedField: "RecruitRank." + field, SourceVersion: "JRC1", ApplyMode: "live_reapply", Description: "按势力当前爵位限制新增征兵。合计城市、关隘和城外部队的健康兵与伤兵，包含运输、撤退兵力；超额保留，降到上限以下后恢复征兵。费用沿用原规则。原版预估显示理论征兵量，实际入库以兵额为准。"}
		if _, ok := v.(bool); ok {
			x.Type = "bool"
		} else {
			x.Type = "int"
			x.Unit = "万"
			x.Min = registryIntPtr(0)
			x.Max = registryIntPtr(1000)
		}
		out = append(out, x)
	}
	add("enabled", "启用爵位征兵上限", "Enabled", d.Enabled)
	add("player", "征兵上限作用于玩家", "Player", d.Player)
	add("ai", "征兵上限作用于AI", "AI", d.AI)
	names := []string{"皇帝", "王", "公", "大司马", "大将军", "中郎将", "州牧", "州刺史", "无爵位", "天公将军"}
	keys := []string{"emperor", "king", "duke", "marshal", "general", "commander", "governor", "inspector", "none", "yellow_turban"}
	for _, i := range []int{8, 7, 6, 5, 4, 3, 2, 1, 0, 9} {
		add(keys[i], names[i]+"兵额上限", fmt.Sprintf("LimitsWan[%d]", i), d.LimitsWan[i])
	}
	return out
}
