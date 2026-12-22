// 群雄策 3.17 R4 · 选自 source/Engine/rebellion_rate28.go，仅保留离线声明。
package main

const rebellionPlayerRate28ID = "global.player_independence_rate_pct"

func migrateRebellionRate28(c *PoliticalRuleConfig) bool {
	if _, ok := c.Values[rebellionPlayerRate28ID]; ok {
		return false
	}
	c.Values[rebellionPlayerRate28ID] = clampPoliticalRuleValue(politicalRuleValue(*c, "global.independence_rate_pct"), 0, 10000)
	return true
}
