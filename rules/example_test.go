package rules_test

import (
	"fmt"

	"qxc.local/community/rules"
)

// 同样的能力值，分管军务和内政时采用不同的保底效率。
func ExampleDistrictEfficiencyPct() {
	military := rules.DefaultMilitaryEfficiencyConfig()
	governance := rules.DefaultGovernanceEfficiencyConfig()
	fmt.Println(rules.DistrictEfficiencyPct(true, true, false, 50, military))
	fmt.Println(rules.DistrictEfficiencyPct(true, true, false, 50, governance))
	// Output:
	// 80
	// 60
}

// 暴击率以万分之一为单位，传入 100 表示原倍率。
func ExampleCritical142Chance() {
	for _, multiplier := range []int{100, 200} {
		fmt.Printf("%.1f%%\n", float64(rules.Critical142Chance(97, multiplier))/100)
	}
	// Output:
	// 9.7%
	// 19.4%
}
