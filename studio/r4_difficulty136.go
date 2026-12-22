// 群雄策 3.17 R4 · 选自 source/Engine/difficulty136.go，仅保留离线声明。
package main

func difficulty136Definitions() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{
		{ID: "settings.difficulty.uniform", Label: "统一难度与基础收益", Category: "内政", Section: "难度与基础收益", Type: "bool", Default: true, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "UniformDifficulty", SourceVersion: "DN1", Description: "各难度的有效判定统一为顶级；普通模式的金钱、兵粮、募兵基础倍率固定为玩家100%、电脑200%，无需选择专家模式。未开启收入覆盖时，专家模式沿用自己的收益。开启收入覆盖时，钱粮募兵采用CKY基础倍率，治理等后续规则继续生效；已有存档的难度名称可能仍显示原选择。取消并应用可恢复原规则。"}}
}
