// 群雄策 3.17 R4 · 选自 source/Engine/delegated_dc2_config.go，仅保留离线声明。
package main

func delegatedDefinitionsDC2() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{{ID: "settings.military.delegated_control", Label: "允许操控委任部队", Category: "军事", Section: "委任部队操控", Type: "bool", Default: true, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "DelegatedControl", SourceVersion: "DC2", Description: "军事菜单可自选武将、兵力与阵形出征，原版创建成功后自动接管；与已有接管部队共用名额。面向普通战斗部队，可在地图单击或框选本势力委任部队，原生命令实际提交后接管。普通编队成员可单独脱离；主将须整组选中并改令。命令窗口可交还AI，同编队一并交还。接管名额取君主与当前军师控制力较高值：95以上5支、90以上4支、80以上3支、70以上2支，其余1支；编队按每支部队计数。控制力下降不强制交还，超额时不能新增接管。回城、消失、易主、重新编队或读档后结束接管；重新应用或关闭工具也结束本次接管。"}}
}
