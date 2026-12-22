// 群雄策 3.17 R4 · 选自 source/Engine/capture_intel_settings_ci1.go，仅保留离线声明。
package main

type captureIntelConfigCI1 struct {
	CaptureEnabled bool `json:"capture_enabled"`
	CapturePlayer  int  `json:"capture_player_pct"`
	CaptureAI      int  `json:"capture_ai_pct"`
	IntelEnabled   bool `json:"intel_enabled"`
	IntelPlayer    int  `json:"intel_player_pct"`
	IntelAI        int  `json:"intel_ai_pct"`
}

func (c captureIntelConfigCI1) values() [4]int {
	return [4]int{c.CapturePlayer, c.CaptureAI, c.IntelPlayer, c.IntelAI}
}

func (c captureIntelConfigCI1) validate() error { return captureIntelValuesValidCI1(c.values()) }

func captureIntelDefinitionsCI1() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{
		{ID: "settings.capture.enabled", Label: "覆盖俘虏武将概率", Category: "军事", Section: "俘虏与军情", Type: "bool", Default: false, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "CaptureIntel.CaptureEnabled", SourceVersion: "CI1", Description: "启用后用下方玩家、电脑倍率覆盖剧本中的俘虏武将概率倍率，普通和专家模式都可用。100%为标准倍率，50%为原生捕获基准减半，并非绝对50%概率；个性、名马等原版判定继续生效。关闭并应用可恢复原值。"},
		{ID: "settings.capture.player_pct", Label: "玩家俘虏武将概率倍率", Category: "军事", Section: "俘虏与军情", Type: "int", Default: 100, Min: registryIntPtr(0), Max: registryIntPtr(500), Unit: "%", ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "CaptureIntel.CapturePlayer", SourceVersion: "CI1", Description: "需开启俘虏覆盖。直接替换原版玩家分支倍率，100%=标准倍率；与原专家倍率不叠加。"},
		{ID: "settings.capture.ai_pct", Label: "电脑俘虏武将概率倍率", Category: "军事", Section: "俘虏与军情", Type: "int", Default: 100, Min: registryIntPtr(0), Max: registryIntPtr(500), Unit: "%", ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "CaptureIntel.CaptureAI", SourceVersion: "CI1", Description: "需开启俘虏覆盖。直接替换原版电脑分支倍率，100%=标准倍率；与原专家倍率不叠加。"},
		{ID: "settings.intel.enabled", Label: "覆盖军情获得倍率", Category: "军事", Section: "俘虏与军情", Type: "bool", Default: false, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "CaptureIntel.IntelEnabled", SourceVersion: "CI1", Description: "启用后用下方玩家、电脑倍率覆盖剧本中的军情获得倍率，普通和专家模式都可用。两处原版计算同步；不清除已有军情。关闭并应用可恢复原值。"},
		{ID: "settings.intel.player_pct", Label: "玩家军情获得倍率", Category: "军事", Section: "俘虏与军情", Type: "int", Default: 100, Min: registryIntPtr(0), Max: registryIntPtr(500), Unit: "%", ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "CaptureIntel.IntelPlayer", SourceVersion: "CI1", Description: "需开启军情覆盖。100%=标准倍率；直接替换原专家倍率。"},
		{ID: "settings.intel.ai_pct", Label: "电脑军情获得倍率", Category: "军事", Section: "俘虏与军情", Type: "int", Default: 100, Min: registryIntPtr(0), Max: registryIntPtr(500), Unit: "%", ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "CaptureIntel.IntelAI", SourceVersion: "CI1", Description: "需开启军情覆盖。100%=标准倍率；直接替换原专家倍率。"},
	}
}
