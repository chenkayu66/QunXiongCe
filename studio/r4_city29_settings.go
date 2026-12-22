// 群雄策 3.17 R4 · 选自 source/Engine/city29_settings.go，仅保留离线声明。
package main

func normalizeCity29Costs(v [3]int) [3]int {
	if v == ([3]int{}) {
		return [3]int{50000, 150000, 300000}
	}
	return v
}
