// 群雄策 3.17 R4 · 选自 source/Engine/gate86_config.go，仅保留离线声明。
package main

import "encoding/json"
import "fmt"

type gatePolicy86Config struct {
	AttackLimitEnabled  bool `json:"attack_limit_enabled"`
	DefenceLimitEnabled bool `json:"defence_limit_enabled"`
	ArcherGuardOnly     bool `json:"archer_guard_only"`
	IdleRecallEnabled   bool `json:"idle_recall_enabled"`
	AttackLimit         int  `json:"attack_limit"`
	DefenceLimit        int  `json:"defence_limit"`
	NearRadius          int  `json:"near_radius"`
	IdleDays            int  `json:"idle_days"`
	StandbyLimit        int  `json:"standby_limit"`
	ReviewDays          int  `json:"review_days"`
	LocalThreatRadius   int  `json:"local_threat_radius"`
}

func defaultGatePolicy86() gatePolicy86Config {
	return gatePolicy86Config{true, true, true, true, 3, 2, 3, 10, 1, 1, 10}
}

func (c *gatePolicy86Config) UnmarshalJSON(b []byte) error {
	type plain gatePolicy86Config
	x := plain(defaultGatePolicy86())
	if err := json.Unmarshal(b, &x); err != nil {
		return err
	}
	*c = gatePolicy86Config(x)
	return nil
}

func (c gatePolicy86Config) validate() error {
	for _, x := range []struct {
		name          string
		value, lo, hi int
	}{
		{"进攻队数上限", c.AttackLimit, 1, 20},
		{"守备队数上限", c.DefenceLimit, 1, 20},
		{"滞留检查距离", c.NearRadius, 1, 10},
		{"撤回等待时间", c.IdleDays, 1, 90},
		{"候补队数", c.StandbyLimit, 0, 5},
		{"复查间隔", c.ReviewDays, 1, 10},
		{"本地威胁检查距离", c.LocalThreatRadius, 1, 20},
	} {
		if x.value < x.lo || x.value > x.hi {
			return fmt.Errorf("关隘%s应为%d～%d", x.name, x.lo, x.hi)
		}
	}
	return nil
}

func gatePolicy86Definitions() []parameterRegistryDefinition {
	d := defaultGatePolicy86()
	var out []parameterRegistryDefinition
	add := func(id, label, field, section, unit, desc string, v interface{}, lo, hi int) {
		x := parameterRegistryDefinition{ID: id, Label: label, Category: "军事", Section: section, Default: v, Owner: "savedDefaults", SavedField: "GatePolicy." + field, SourceVersion: "G86", ApplyMode: "live_reapply", Unit: unit, Description: desc}
		if _, ok := v.(bool); ok {
			x.Type = "bool"
		} else {
			x.Type = "int"
			x.Min = registryIntPtr(lo)
			x.Max = registryIntPtr(hi)
		}
		out = append(out, x)
	}
	add("settings.ai.gate.attack_limit_enabled", "关隘进攻停止增派", "AttackLimitEnabled", "AI关隘攻防", "", "计算本关已有进攻部队和在途部队；原版整批首次出征可能短暂超过上限。", d.AttackLimitEnabled, 0, 0)
	add("settings.ai.gate.defence_limit_enabled", "关隘守备停止增派", "DefenceLimitEnabled", "AI关隘攻防", "", "仅限制被围关隘的专门迎击出征；普通城市防守、救援和运输沿用原版。", d.DefenceLimitEnabled, 0, 0)
	add("settings.ai.gate.archer_guard_only", "被围关隘守军只用雁行", "ArcherGuardOnly", "AI关隘攻防", "", "只放行原版已经选为雁行的守关出征；不授予武将新阵形。", d.ArcherGuardOnly, 0, 0)
	add("settings.ai.gate.idle_recall_enabled", "撤回关前滞留多余部队", "IdleRecallEnabled", "AI关隘攻防", "", "持续停在关前且无相关主动攻击的多余队伍才进入撤回；有效参战部队受到保护。", d.IdleRecallEnabled, 0, 0)
	add("settings.ai.gate.attack_limit", "关隘进攻队数上限", "AttackLimit", "AI关隘攻防", "队", "候补包含在总上限内；不会因瞬时超额强行撤回正在参战的部队。", d.AttackLimit, 1, 20)
	add("settings.ai.gate.defence_limit", "关隘守备队数上限", "DefenceLimit", "AI关隘攻防", "队", "跨来源城合计，包含明确赴本关和当前批次成功创建的守军。", d.DefenceLimit, 1, 20)
	add("settings.ai.gate.near_radius", "关前滞留检查距离", "NearRadius", "AI关隘攻防", "格", "只是滞留检查范围，使用原版六角格距离；不改变射程。", d.NearRadius, 1, 10)
	add("settings.ai.gate.idle_days", "无效滞留撤回等待", "IdleDays", "AI关隘攻防", "游戏日", "移动或相关主动攻击会重新开始等待；读档后重新观察。", d.IdleDays, 1, 90)
	add("settings.ai.gate.standby_limit", "每关最多保留候补", "StandbyLimit", "AI关隘攻防", "队", "在总上限内保留，设置0表示不留候补。", d.StandbyLimit, 0, 5)
	add("settings.ai.gate.review_days", "关隘状态复查间隔", "ReviewDays", "AI关隘攻防", "游戏日", "控制撤回尝试的间隔；只使用同游戏日确认的主动攻击关系。", d.ReviewDays, 1, 10)
	add("settings.ai.reserve.local_threat_radius", "来源城本地威胁检查距离", "LocalThreatRadius", "AI逐城留守", "格", "沿用原版最低留兵，并保护本城范围内实际来敌所需兵力。", d.LocalThreatRadius, 1, 20)
	return out
}
