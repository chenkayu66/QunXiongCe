// 群雄策 3.17 R4 · 选自 source/Engine/fire_population_p2.go，仅保留离线声明。
package main

const firePopulationDefaultP2 = 10

func firePopulationDefinitionsP2() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{{ID: "settings.fire.population.loss.pct", Label: "火烧人口损耗倍率", Category: "军事", Section: "战法", Type: "int", Default: firePopulationDefaultP2, Min: registryIntPtr(0), Max: registryIntPtr(100), Unit: "%", ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "FirePopulationLossPct", SourceVersion: "POP2", Description: "按原本火烧人口损耗乘此比例，保留原有减免和人口下限。10%为原损耗的一成，100%恢复原损耗，0%停止火烧扣人口；玩家与电脑一致。"}}
}
