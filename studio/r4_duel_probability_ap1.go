// 群雄策 3.17 R4 · 选自 source/Engine/duel_probability_ap1.go，仅保留离线声明。
package main

import "fmt"

type duelProbabilityConfigAP1 struct {
	Enabled bool `json:"enabled"`
	Pct     int  `json:"pct"`
}

func (c duelProbabilityConfigAP1) validate() error {
	if c.Pct < 0 || c.Pct > 500 {
		return fmt.Errorf("单挑概率倍率应为0～500%%")
	}
	return nil
}

func duelProbabilityDefinitionsAP1() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{
		{ID: "settings.duel.probability.enabled", Label: "调整单挑发生概率", Category: "军事", Section: "单挑", Type: "bool", Default: false, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "DuelProbability.Enabled", SourceVersion: "AP1", Description: "调整原版专家模式的单挑概率倍率，玩家和电脑一致；需开启游戏专家模式。关闭并应用可恢复本次接管前的数值。"},
		{ID: "settings.duel.probability.pct", Label: "单挑发生概率倍率", Category: "军事", Section: "单挑", Type: "int", Default: 100, Min: registryIntPtr(0), Max: registryIntPtr(500), Unit: "%", ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "DuelProbability.Pct", SourceVersion: "AP1", Description: "原版专家设置中的单挑概率倍率。100%为标准倍率，200%为两倍，0%关闭普通单挑触发流程；不是绝对发生概率。武将、战场条件、原版概率封顶和单次进行次数上限仍然生效。"},
	}
}
