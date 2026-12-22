// 群雄策 3.17 R4 · 选自 source/Engine/main_staff_ps2.go，仅保留离线声明。
package main

const mainStaffParameterPS2 = "settings.domestic.main.auto"

func mainStaffDefinitionsPS2() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{{ID: mainStaffParameterPS2, Label: "主军团自动内政", Category: "内政", Section: "自动人员安排", Type: "bool", Default: false, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "MainDistrictAutoDomestic", SourceVersion: "PS2", Description: "默认关闭。开启后自动安排玩家主军团的募兵、训练与内政担当，先保证募兵、训练，再补内政空位。关闭后停止后续自动安排，现有担当保留；玩家其他军团和电脑始终生效。"}, {ID: "settings.domestic.main.recruit", Label: "主军团自动征兵", Category: "内政", Section: "自动人员安排", Type: "bool", Default: true, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "MainDistrictAutoRecruit", SourceVersion: "PS2", Description: "仅在主军团自动内政开启时生效。关闭后撤下征兵担当，只自动安排训练和内政。对应游戏内的排除征兵。"}}
}
