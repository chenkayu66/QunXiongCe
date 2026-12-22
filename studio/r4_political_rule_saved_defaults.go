// 群雄策 3.17 R4 · 选自 source/Engine/political_rule_saved_defaults.go，仅保留离线声明。
package main

import "fmt"

const savedDefaultsPoliticalRuleVersion = 29

func validateSavedDefaultsPoliticalRules(d savedDefaults) error {
	if d.Version < savedDefaultsPoliticalRuleVersion {
		return nil
	}
	cfg, _, e := migratePoliticalRuleConfig(d.PoliticalRules)
	if e != nil {
		return e
	}
	if e = validatePoliticalRuleConfig(cfg); e != nil {
		return e
	}
	if d.RebellionRiskPct != politicalRuleValue(cfg, "global.independence_rate_pct") {
		return fmt.Errorf("独立发生率快捷值与统一政治参数不一致")
	}
	return nil
}
