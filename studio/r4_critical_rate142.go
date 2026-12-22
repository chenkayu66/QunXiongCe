// 群雄策 3.17 R4 · 选自 source/Engine/critical_rate142.go，仅保留离线声明。
package main

func critical142Definitions() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{
		{ID: "settings.tactic.critical.enabled", Label: "启用战法暴击", Category: "军事", Section: "战法", Type: "bool", Default: true, ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "TC3", SavedField: "CriticalEnabled", Description: "战法成功后独立进行暴击判定；关闭则停止暴击，不改变战法原有成功率。暴击需要统一战法成功率判断处于开启状态。"},
		{ID: "settings.tactic.critical.rate_pct", Label: "战法暴击概率倍率", Category: "军事", Section: "战法", Type: "int", Default: 100, Min: registryIntPtr(0), Max: registryIntPtr(900), Unit: "%", ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "TC3", SavedField: "CriticalRatePct", Description: "暴击概率＝武力或智力÷10%×此倍率。100%保留原规则，例如武力97为9.7%；200%为19.4%。每次施放独立判定一次暴击，成功的效果按结果强化；失败与抵抗照常，最高概率100%。"},
	}
}
