// 群雄策 3.17 R4 · 选自 source/Engine/parameter_registry_phase14_extra.go，仅保留离线声明。
package main

func parameterRegistryPhase14ExtraDefinitions() []parameterRegistryDefinition {
	c := defaultCohortConfig()
	defs := []parameterRegistryDefinition{
		{ID: "settings.personnel.office27", Label: "功劳加权封官（电脑与一键封官）", Category: "人事", Section: "官职与任用", Type: "bool", Default: true, ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "v46", SavedField: "OfficeRanking27", Description: "先分文武：基础统率＋武力>140，或统率＋智力>160为武职。两轮都按文武分类；同类无人可任时留空位，不再跨文武补缺。武官：功劳55%＋统率30%＋智力15%；文官：功劳60%＋政治30%＋智力10%。综合官职取两套较高分。功劳以本轮候选最高值为100；基础能力上限100。外出人物仍可参与封官：所属须为本势力有效城市，保留人物状态、原官职加成及后续授官资格。"},
		{ID: "settings.personnel.district27", Label: "都督按前后方选人（AI重组）", Category: "人事", Section: "官职与任用", Type: "bool", Default: true, ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "v46", SavedField: "DistrictRanking27", Description: "功劳65%＋前线统率／后方政治35%。本轮拟辖城市接触敌对据点算前线，按真实邻接及敌我判定；识别不完整沿用原排序。只接入已确认的AI重组入口，首军团仍由君主统率。"},
		{ID: "settings.personnel.governor27", Label: "太守按官职层级、功劳排序", Category: "人事", Section: "官职与任用", Type: "bool", Default: true, ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "v46", SavedField: "GovernorRanking27", Description: "普通官职每4职一层，同层按功劳降序，再按人物ID。保留君主、都督和手动太守优先。特殊官制沿用原排序；所属城市候选开关独立。"},

		{ID: "settings.direct_control.penalty", Label: "启用玩家直辖超限惩罚", Category: "内政", Section: "直辖超限惩罚", Type: "bool", Default: true, ApplyMode: "live_reapply", Description: "玩家主军团直辖3城免罚；玩家委任军团基础8城，控制力50后每满10点加1城，最多13城。每超1城降低10点效率，扣减受所设下限约束；AI免罚。", Owner: "savedDefaults", SourceVersion: "v44", SavedField: "DirectControlPenalty"},
		{ID: "settings.direct_control.min_pct", Label: "直辖超限系数下限", Category: "内政", Section: "直辖超限惩罚", Type: "int", Default: 50, Min: registryIntPtr(0), Max: registryIntPtr(100), Unit: "%", ApplyMode: "live_reapply", Description: "保留超限扣减下限：50%时最多扣50个百分点；能力、班底与扣减统一结算。", Owner: "savedDefaults", SourceVersion: "v44", SavedField: "DirectControlMinPct"},
		{ID: "settings.cohort.enabled", Label: "启用军团人脉收益", Category: "人事", Section: "军团组织 · 班底人脉", Type: "bool", Default: c.Enabled, ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "v44", SavedField: "Cohort.Enabled"},
		{ID: "settings.cohort.player", Label: "班底收益作用于玩家", Category: "人事", Section: "军团组织 · 班底人脉", Type: "bool", Default: c.Player, ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "v44", SavedField: "Cohort.Player"},
		{ID: "settings.cohort.ai", Label: "班底收益作用于AI", Category: "人事", Section: "军团组织 · 班底人脉", Type: "bool", Default: c.AI, ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "v44", SavedField: "Cohort.AI"},
		{ID: "settings.cohort.main", Label: "班底收益包含主军团", Category: "人事", Section: "军团组织 · 班底人脉", Type: "bool", Default: c.Main, ApplyMode: "live_reapply", Description: "此开关独立于原军团长能力公式的‘主军团也生效’。", Owner: "savedDefaults", SourceVersion: "v44", SavedField: "Cohort.Main"},
	}
	for i, v := range [3]int{50000, 150000, 300000} {
		defs = append(defs, parameterRegistryDefinition{ID: "settings.city.expand.cost." + []string{"small", "medium", "large"}[i], Label: []string{"小城升中城费用", "中城升大城费用", "大城升巨城费用"}[i], Category: "内政", Section: "城市扩建", Type: "int", Default: v, Min: registryIntPtr(1), Max: registryIntPtr(500000000), Unit: "金", ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "UI29", SavedField: "CityUpgradeCosts[" + []string{"0", "1", "2"}[i] + "]", Description: "外置城市菜单‘扩建城池’按钮使用本城金钱。资金不足或已是巨城不可扩建；高于当前容量的费用需先调整城市容量。"})
	}
	for i, v := range c.Months {
		defs = append(defs, parameterRegistryDefinition{ID: "settings.cohort.month." + []string{"1", "2", "3", "4"}[i], Label: "班底共事月份起点" + []string{"1", "2", "3", "4"}[i], Category: "人事", Section: "军团组织 · 班底人脉", Type: "int", Default: v, Min: registryIntPtr(1), Max: registryIntPtr(48), Unit: "月", ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "v44", SavedField: "Cohort.Months[" + []string{"0", "1", "2", "3"}[i] + "]"})
	}
	for i, v := range c.Weights {
		defs = append(defs, parameterRegistryDefinition{ID: "settings.cohort.weight." + []string{"0", "1", "2", "3", "4"}[i], Label: "班底个人权重" + []string{"0", "1", "2", "3", "4"}[i], Category: "人事", Section: "军团组织 · 班底人脉", Type: "int", Default: v, Min: registryIntPtr(0), Max: registryIntPtr(100), Unit: "%", ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "v44", SavedField: "Cohort.Weights[" + []string{"0", "1", "2", "3", "4"}[i] + "]"})
	}
	for i, v := range c.Stability {
		defs = append(defs, parameterRegistryDefinition{ID: "settings.cohort.stability." + []string{"1", "2", "3", "4"}[i], Label: "班底稳定度起点" + []string{"1", "2", "3", "4"}[i], Category: "人事", Section: "军团组织 · 班底人脉", Type: "int", Default: v, Min: registryIntPtr(1), Max: registryIntPtr(100), Unit: "%", ApplyMode: "live_reapply", Owner: "savedDefaults", SourceVersion: "v44", SavedField: "Cohort.Stability[" + []string{"0", "1", "2", "3"}[i] + "]"})
	}
	for i, v := range c.Military {
		defs = append(defs, parameterRegistryDefinition{ID: "settings.cohort.military_bonus_pct." + []string{"0", "1", "2", "3", "4"}[i], Label: "班底军事加成上限", Category: "人事", Section: "军团组织 · 班底人脉", Type: "int", Default: v, Min: registryIntPtr(0), Max: registryIntPtr(100), Unit: "%", ApplyMode: "live_reapply", Description: "加成＝本军团人脉分×上限÷100；默认上限10%，连续计算。", Owner: "savedDefaults", SourceVersion: "v44", SavedField: "Cohort.Military[" + []string{"0", "1", "2", "3", "4"}[i] + "]"})
	}
	for i, v := range c.Governance {
		defs = append(defs, parameterRegistryDefinition{ID: "settings.cohort.governance_bonus_pct." + []string{"0", "1", "2", "3", "4"}[i], Label: "班底内政加成上限", Category: "人事", Section: "军团组织 · 班底人脉", Type: "int", Default: v, Min: registryIntPtr(0), Max: registryIntPtr(100), Unit: "%", ApplyMode: "live_reapply", Description: "加成＝本军团人脉分×上限÷100；默认上限10%，连续计算。", Owner: "savedDefaults", SourceVersion: "v44", SavedField: "Cohort.Governance[" + []string{"0", "1", "2", "3", "4"}[i] + "]"})
	}
	return defs
}
