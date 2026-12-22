// 群雄策 3.17 R4 · 选自 source/Engine/commander_aura102.go，仅保留离线声明。
package main

type commanderAura102Config struct {
	Enabled bool `json:"enabled"`
}

func commanderAura102Definitions() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{{
		ID: "settings.battle.commander_aura.enabled", Label: "主将统帅加成", Category: "军事", Section: "主将统帅",
		Type: "bool", Default: true, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "CommanderAura.Enabled", SourceVersion: "UI126-CA3",
		Description: "第一档编组的主帅按君主、都督优先；随后综合类官职与武官优先，再按官职品级、统率比较，太守身份不额外优先。玩家和AI同规则。同组基础统率低于75的其他武将，主帅基础统率≥75时，按40%～90%补足成员距75的差额：临时增加 round((75－自身基础统率)×(0.40＋0.02×(min(主帅基础统率,100)－75)))。主帅75/80/90/100时分别补足40%/50%/70%/90%，低于75无加成；成员基础统率75及以上不变。配置个性主帅阈值效果时，以主帅当前统帅加该效果偏移替换75这个加成目标值，补足比例保持；默认主帅仍用75。保留宝物、官职等修正，不写回武将能力，不叠加，也不随镜头缩放改变。",
	}}
}
