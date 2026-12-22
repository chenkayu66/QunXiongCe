// 群雄策 3.17 R4 · 选自 source/Engine/field_reward144.go，仅保留离线声明。
package main

func fieldReward144Definitions() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{{ID: "settings.personnel.away_reward", Label: "允许城外褒奖", Category: "人事", Section: "功劳与行赏", Type: "bool", Default: true, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "AwayReward", SourceVersion: "RWD1", Description: "允许所属据点仍属己方、符合原有资格的出征主将在部队执行命令时接受褒奖。费用、忠诚和本回合次数限制沿用原规则。"}}
}
