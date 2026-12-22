// 群雄策 3.17 R4 · 选自 source/Engine/away_work_aw1.go，仅保留离线声明。
package main

func awayWorkDefinitionsAW1() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{{ID: "settings.domestic.away_no_penalty", Label: "武将在外不降低内政效率", Category: "内政", Section: "开发与人员分工", Type: "bool", Default: true, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "AwayWorkNoPenalty", SourceVersion: "AW1", Description: "仍担任内政、募兵或训练工作的武将出阵、移动、执行任务时，开发、治安、募兵和训练按正常效率计算，对玩家和电脑均生效。仍需任命负责人，并满足原有资金、兵额和上限等条件。取消并应用可恢复原规则。"}}
}
