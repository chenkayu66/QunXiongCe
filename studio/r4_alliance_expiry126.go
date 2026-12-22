// 群雄策 3.17 R4 · 选自 source/Engine/alliance_expiry126.go，仅保留离线声明。
package main

func allianceExpiry126Definitions() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{{
		ID: "settings.diplomacy.alliance_expiry_loyalty_off", Label: "豁免AI同盟到期驻军忠诚惩罚",
		Category: "外交", Section: "同盟工具", Type: "bool", Default: true, ApplyMode: "live_reapply",
		Owner: "savedDefaults", SavedField: "AllianceExpiryLoyaltyOff", SourceVersion: "UI130-AL2",
		Description: "开启后，同盟自然到期时，AI部队留在原盟友领土不会因此降低武将忠诚；关闭后AI按原规则处理。玩家的解盟及同盟到期忠诚惩罚固定关闭。同盟结束与外交关系变化照常。",
	}}
}
