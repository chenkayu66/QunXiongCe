// 群雄策 3.17 R4 · 选自 source/Engine/emergency_defence_fd1.go，仅保留离线声明。
package main

func emergencyDefinitionsFD1() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{{
		ID: "settings.ai.emergency_defence", Label: "低耐久应急迎敌", Category: "军事", Section: "AI应急迎敌", Type: "bool", Default: true, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "EmergencyDefence", SourceVersion: "FD1",
		Description: "城市耐久低于1500且正被敌军攻击时，原版军团AI本轮处理结束仍未派出迎敌部队，再从本城补派。电脑及玩家委任军团适用，主军团不适用。每城每回合最多补派一批、最多3队，留守5000兵；沿用原版出征资格与费用。",
	}}
}
