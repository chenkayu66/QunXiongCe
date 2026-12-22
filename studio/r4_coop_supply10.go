// 群雄策 3.17 R4 · 选自 source/Engine/coop_supply10.go，仅保留离线声明。
package main

func coopSupplyDefinitions70() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{
		{ID: "settings.coop_supply.override10", Label: "合作与断粮效果强制10%", Category: "军事", Section: "合作与断粮效果", Type: "bool", Default: true, ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "UI80", SavedField: "CoopSupplyOverride10", Description: "合作能力额外加成、断粮士气下降和止步／混乱时间采用原版10%倍率，玩家与AI一致；连携战法触发概率保持当前规则。整数取整沿用原版，现有部队在原版刷新时更新。关闭并应用后恢复当前剧本规则。"},
	}
}
