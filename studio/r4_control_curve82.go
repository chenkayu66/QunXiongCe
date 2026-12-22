// 群雄策 3.17 R4 · 选自 source/Engine/control_curve82.go，仅保留离线声明。
package main

const controlCurve82ID = "control.factor.continuous"

func migrateControlCurve82(c *PoliticalRuleConfig) bool {
	if c == nil {
		return false
	}
	if c.Values == nil {
		c.Values = make(map[string]int)
	}
	if c.Values[controlCurve82ID] == 1 {
		return false
	}
	c.Values[controlCurve82ID] = 1
	return true
}
