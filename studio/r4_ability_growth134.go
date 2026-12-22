// 群雄策 3.17 R4 · 选自 source/Engine/ability_growth134.go，仅保留离线声明。
package main

import "encoding/json"
import "fmt"

type abilityGrowth134Config struct {
	Disable    bool `json:"disable"`
	HighXP     bool `json:"high_xp"`
	Multiplier int  `json:"multiplier"`
}

func defaultAbilityGrowth134() abilityGrowth134Config {
	return abilityGrowth134Config{Multiplier: 100}
}

func (c *abilityGrowth134Config) UnmarshalJSON(b []byte) error {
	type plain abilityGrowth134Config
	x := plain(defaultAbilityGrowth134())
	if err := json.Unmarshal(b, &x); err != nil {
		return err
	}
	*c = abilityGrowth134Config(x)
	return nil
}

func (c abilityGrowth134Config) validate() error {
	if c.Multiplier < 2 || c.Multiplier > 1000 {
		return fmt.Errorf("能力成长所需经验倍率必须在2～1000之间")
	}
	return nil
}

func abilityGrowth134Definitions() []parameterRegistryDefinition {
	return []parameterRegistryDefinition{
		{ID: "settings.personnel.growth.disable", Label: "关闭能力成长", Category: "人事", Section: "能力成长", Type: "bool", Default: false, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "AbilityGrowth.Disable", SourceVersion: "AG1", Description: "停止统率、武力、智力、政治、魅力的自然经验与成长，潜在个性也受影响，玩家与AI一致。保留已有能力和经验；宝物、官职等临时加成照常。关闭此开关并应用后恢复成长。功劳上限为30000。"},
		{ID: "settings.personnel.growth.high_xp", Label: "大幅提高成长所需经验", Category: "人事", Section: "能力成长", Type: "bool", Default: false, ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "AbilityGrowth.HighXP", SourceVersion: "AG1", Description: "按下方倍率提高五项能力的累计经验门槛，默认100倍；已有能力和经验保留，潜在个性使用相同门槛。若同时关闭能力成长，则停止获得经验和提升能力。恢复原门槛后，已积累经验可能在下一次结算时补升能力。直接授予能力等级的特殊事件沿用原有效果。"},
		{ID: "settings.personnel.growth.xp_multiplier", Label: "成长所需经验倍率", Category: "人事", Section: "能力成长", Type: "int", Default: 100, Min: registryIntPtr(2), Max: registryIntPtr(1000), Unit: "倍", ApplyMode: "live_reapply", Owner: "savedDefaults", SavedField: "AbilityGrowth.Multiplier", SourceVersion: "AG1", Description: "仅在“大幅提高成长所需经验”开启时生效。提高每一级的累计经验门槛，经验获取量沿用当前规则。"},
	}
}
