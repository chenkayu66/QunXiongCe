// 群雄策 3.17 R4 · 选自 source/Engine/cohort_stability.go，仅保留离线声明。
package main

import "fmt"

type cohortConfig struct {
	Enabled    bool   `json:"enabled"`
	Player     bool   `json:"player"`
	AI         bool   `json:"ai"`
	Main       bool   `json:"main"`
	Months     [4]int `json:"month_thresholds"`
	Weights    [5]int `json:"member_weights"`
	Stability  [4]int `json:"stability_thresholds"`
	Military   [5]int `json:"military_bonus_pct"`
	Governance [5]int `json:"governance_bonus_pct"`
}

func defaultCohortConfig() cohortConfig {
	return cohortConfig{true, true, true, true, [4]int{6, 12, 24, 48}, [5]int{0, 25, 50, 75, 100}, [4]int{20, 40, 60, 80}, [5]int{0, 1, 2, 3, 10}, [5]int{0, 1, 2, 3, 10}}
}

func validateCohortConfig(c cohortConfig) error {
	if c == (cohortConfig{}) {
		return nil
	}
	for _, x := range []struct {
		name   string
		v      []int
		max    int
		strict bool
	}{
		{"共事月份", c.Months[:], 48, true}, {"班底权重", c.Weights[:], 100, false},
		{"稳定度门槛", c.Stability[:], 100, true}, {"军事收益", c.Military[:], 100, false}, {"治理收益", c.Governance[:], 100, false},
	} {
		for i, v := range x.v {
			if v < 0 || v > x.max || (x.strict && (v == 0 || i > 0 && v <= x.v[i-1])) {
				return fmt.Errorf("%s须在0～%d内；门槛须为正数并严格递增", x.name, x.max)
			}
		}
	}
	return nil
}
