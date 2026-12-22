// 群雄策 3.17 R4 · 选自 source/Engine/ruler_children58.go，仅保留离线声明。
package main

import "fmt"

type rulerChildrenConfig struct {
	Enabled       bool `json:"enabled"`
	Player        bool `json:"player"`
	AI            bool `json:"ai"`
	AnnualChance  int  `json:"annual_chance_percent"`
	CheckInterval int  `json:"check_interval_days"`
	AgeMin        int  `json:"adult_age_min"`
	AgeMax        int  `json:"adult_age_max"`
	FemalePercent int  `json:"female_percent"`
	ExcellentBP   int  `json:"excellent_per_10000"`
	GeniusBP      int  `json:"genius_per_10000"`
	NormalMin     int  `json:"normal_ability_min"`
	NormalMax     int  `json:"normal_ability_max"`
	ExcellentMin  int  `json:"excellent_ability_min"`
	ExcellentMax  int  `json:"excellent_ability_max"`
	GeniusMin     int  `json:"genius_ability_min"`
	GeniusMax     int  `json:"genius_ability_max"`
	AllowSameYear bool `json:"test_allow_same_year"`
	CheckNow      bool `json:"-"`
}

func defaultRulerChildrenConfig() rulerChildrenConfig {
	return rulerChildrenConfig{Enabled: true, Player: true, AI: true, AnnualChance: 20, CheckInterval: 360, AgeMin: 15, AgeMax: 18,
		FemalePercent: 50, ExcellentBP: 100, GeniusBP: 1,
		NormalMin: 25, NormalMax: 70, ExcellentMin: 65, ExcellentMax: 85, GeniusMin: 85, GeniusMax: 95}
}

func validateRulerChildrenConfig(c rulerChildrenConfig) error {
	if c == (rulerChildrenConfig{}) {
		return nil
	}
	for _, r := range []struct {
		name      string
		v, lo, hi int
	}{
		{"成年子嗣每次概率", c.AnnualChance, 0, 100}, {"检测间隔", c.CheckInterval, 1, 3600},
		{"成年年龄下限", c.AgeMin, 15, 60}, {"成年年龄上限", c.AgeMax, 15, 60},
		{"女性比例", c.FemalePercent, 0, 100}, {"优秀万分比", c.ExcellentBP, 0, 10000},
		{"天才万分比", c.GeniusBP, 0, 10000},
		{"普通能力下限", c.NormalMin, 0, 100}, {"普通能力上限", c.NormalMax, 0, 100},
		{"优秀能力下限", c.ExcellentMin, 0, 100}, {"优秀能力上限", c.ExcellentMax, 0, 100},
		{"天才能力下限", c.GeniusMin, 0, 100}, {"天才能力上限", c.GeniusMax, 0, 100},
	} {
		if r.v < r.lo || r.v > r.hi {
			return fmt.Errorf("%s须在%d～%d之间", r.name, r.lo, r.hi)
		}
	}
	if c.AgeMin > c.AgeMax || c.NormalMin > c.NormalMax || c.ExcellentMin > c.ExcellentMax || c.GeniusMin > c.GeniusMax {
		return fmt.Errorf("子嗣年龄与各类能力范围的下限不能高于上限")
	}
	return nil
}

func rulerChildrenDefinitions58() []parameterRegistryDefinition {
	c := defaultRulerChildrenConfig()
	makeDef := func(id, label, field, typ string, value interface{}, lo, hi int, unit, note string) parameterRegistryDefinition {
		d := parameterRegistryDefinition{ID: "settings.ruler_children." + id, Label: label, Category: "人事", Section: "宗室 · 成年子嗣",
			Type: typ, Default: value, Unit: unit, ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "UI59", SavedField: "RulerChildren." + field, Description: note}
		if typ == "int" {
			d.Min = registryIntPtr(lo)
			d.Max = registryIntPtr(hi)
		}
		return d
	}
	return []parameterRegistryDefinition{
		makeDef("player", "成年子嗣作用于玩家", "Player", "bool", c.Player, 0, 0, "", "可单独启用玩家君主；定向测试时建议保留玩家并关闭AI。"),
		makeDef("ai", "成年子嗣作用于AI", "AI", "bool", c.AI, 0, 0, "", "控制AI君主是否参加相同子嗣检查，各自只按真实男性儿子计数；已有3个儿子停止新增。"),
		makeDef("enabled", "君主随机成年子嗣", "Enabled", "bool", c.Enabled, 0, 0, "", "检查男性君主，真实男性儿子3个及以上停止，女儿不占上限。原版与新增、未登场、死亡、其他势力儿子均计数。有有效妻子设母亲，否则只设父亲。原版新武将头像男性101、女性66，排除战局全部已占用头像，耗尽跳过。仅复用原版空槽，由原版登场入仕。政策、阵型、战法和个性随机采用有效原生武将组合，五维仍按本页参数生成。关闭仅停止新增；接入与读档补正旧版错误主义及已生成子嗣的空能力项。"),
		makeDef("annual_chance", "成年子嗣每次检查概率", "AnnualChance", "int", c.AnnualChance, 0, 100, "%", "默认20%。测试改100%即可保证合格人物通过概率；0%停止新增。普通模式同一君主同年最多登记一人。"),
		makeDef("check_interval_days", "子嗣检测间隔", "CheckInterval", "int", c.CheckInterval, 1, 3600, "游戏日", "默认360日。测试可改1或10日；仍由已有政治入口在下次游戏检查中处理，不新开线程。普通模式同年限制仍有效；短周期连续测试另开启允许同年新增。"),
		makeDef("adult_age_min", "子嗣成年年龄下限", "AgeMin", "int", c.AgeMin, 15, 60, "岁", "新人物年龄下限。君主必须比子嗣至少大15岁；不满足则跳过。测试建议下限和上限均设15。"),
		makeDef("adult_age_max", "子嗣成年年龄上限", "AgeMax", "int", c.AgeMax, 15, 60, "岁", "实际随机上限同时受父亲年龄减15岁限制；不改原版历史人物的出生年。"),
		makeDef("female_percent", "新增子嗣女性比例", "FemalePercent", "int", c.FemalePercent, 0, 100, "%", "0%全为儿子，100%全为女儿。只计算男性儿子上限，女儿不占上限；普通模式同年最多新增一人，男女共用该间隔。"),
		makeDef("excellent_per_10000", "优秀子嗣出现率（万分比）", "ExcellentBP", "int", c.ExcellentBP, 0, 10000, "/10000", "在没有抽中天才的子嗣中判定优秀。100表示1%，10000表示必为优秀；测试优秀时将天才率设0。"),
		makeDef("genius_per_10000", "天才子嗣出现率（万分比）", "GeniusBP", "int", c.GeniusBP, 0, 10000, "/10000", "优先判定天才。默认1表示万分之一；测试可设10000，保证合格子嗣是天才。"),
		makeDef("normal_ability_min", "普通子嗣五维下限", "NormalMin", "int", c.NormalMin, 0, 100, "能力", "统率、武力、智力、政治、魅力各自在对应范围内随机。下限等于上限可定向测试显示。"),
		makeDef("normal_ability_max", "普通子嗣五维上限", "NormalMax", "int", c.NormalMax, 0, 100, "能力", "不影响优秀和天才两类的能力范围。"),
		makeDef("excellent_ability_min", "优秀子嗣五维下限", "ExcellentMin", "int", c.ExcellentMin, 0, 100, "能力", "优秀类使用的能力下限。"),
		makeDef("excellent_ability_max", "优秀子嗣五维上限", "ExcellentMax", "int", c.ExcellentMax, 0, 100, "能力", "优秀类使用的能力上限。"),
		makeDef("genius_ability_min", "天才子嗣五维下限", "GeniusMin", "int", c.GeniusMin, 0, 100, "能力", "天才类使用的能力下限。"),
		makeDef("genius_ability_max", "天才子嗣五维上限", "GeniusMax", "int", c.GeniusMax, 0, 100, "能力", "天才类使用的能力上限，最高100。"),
		makeDef("test_allow_same_year", "测试：允许同年连续新增", "AllowSameYear", "bool", false, 0, 0, "", "测试时允许同年按检测间隔或一次检查命令连续登记；已有3个真实男性儿子就停止，女儿不占该上限。正式游玩建议关闭。新增人物仍受原版200个空槽总容量限制。"),
		makeDef("check_now", "测试：立即检查一次", "CheckNow", "bool", false, 0, 0, "", "勾选并应用后，下一次安全的原生政治入口跳过等待并检查一次；处理后自动复位，不保存进默认配置。仍遵守子女数量、年龄、概率和空槽条件；要保证登记先把概率改100%。原版登场检查决定实际入仕时刻。"),
	}
}
