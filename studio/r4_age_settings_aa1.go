// 群雄策 3.17 R4 · 选自 source/Engine/age_settings_aa1.go，仅保留离线声明。
package main

func ageDefinitionsAA1() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{{ID: "settings.personnel.age.disable", Label: "关闭年龄能力变化", Category: "人事", Section: "年龄与能力", Type: "bool", Default: false, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "AgeAbilitiesDisabled", SourceVersion: "AA1", Description: "默认开启。统率、武力、智力、政治随年龄变化，魅力保持原值。孙策、周瑜等12人按能力分别早熟、晚成或延缓衰退；原版无年龄模式自动保留原能力。年龄变化后的基础能力用正常颜色显示；受伤、宝物、官职保留原有效果。保留原始能力和成长经验，关闭并应用后恢复。玩家与AI一致。"}}
}
