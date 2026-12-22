// 群雄策 3.17 R4 · 选自 source/Engine/siege137.go，仅保留离线声明。
package main

func siege137Definitions() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{{
		ID: "settings.ai.siege_only", Label: "AI非攻城任务禁用兵器", Category: "军事", Section: "AI出兵阵形", Type: "bool",
		Default: true, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "AISiegeOnly", SourceVersion: "SS1",
		Description: "AI及委任军团的建造、占地、防守和迎敌不使用井阑、冲车、投石；攻击敌方城市或关隘时保留兵器。玩家手动出征不受影响；已在野外的部队保持原阵形。",
	}}
}
