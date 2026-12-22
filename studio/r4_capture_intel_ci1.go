// 群雄策 3.17 R4 · 选自 source/Engine/capture_intel_ci1.go，仅保留离线声明。
package main

import "fmt"

func captureIntelValuesValidCI1(v [4]int) error {
	for _, n := range v {
		if n < 0 || n > 500 {
			return fmt.Errorf("俘虏与军情倍率必须在0～500%%之间")
		}
	}
	return nil
}
