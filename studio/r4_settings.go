// 群雄策 3.17 R4 · 选自 source/Engine/CKYai_EA1.1.0.go，仅保留离线声明。
package main

import "fmt"
import "errors"

const savedDefaultsCurrentVersion = 62

type savedDefaults struct {
	MainDistrictAutoRecruit  bool                     `json:"main_district_auto_recruit"`
	MainDistrictAutoDomestic bool                     `json:"main_district_auto_domestic"`
	DuelProbability          duelProbabilityConfigAP1 `json:"duel_probability"`
	FirePopulationLossPct    int                      `json:"fire_population_loss_pct"`
	CaptureIntel             captureIntelConfigCI1    `json:"capture_intel_ci1"`
	DelegatedControl         bool                     `json:"delegated_control_dc2"`
	RecruitRank              recruitRankJRC1Config    `json:"recruit_rank_jrc1"`
	AwayReward               bool                     `json:"away_reward144"`
	CriticalEnabled          bool                     `json:"tactic_critical_enabled"`
	CriticalRatePct          int                      `json:"tactic_critical_rate_pct"`
	AgeAbilitiesDisabled     bool                     `json:"age_abilities_disabled"`
	AbilityGrowth            abilityGrowth134Config   `json:"ability_growth134"`
	AwayWorkNoPenalty        bool                     `json:"away_work_no_penalty"`
	UniformDifficulty        bool                     `json:"uniform_difficulty"`
	EmergencyDefence         bool                     `json:"emergency_defence_fd1"`
	AISiegeOnly              bool                     `json:"ai_siege_only"`
	AllianceExpiryLoyaltyOff bool                     `json:"alliance_expiry_loyalty_off"`
	CommanderAura            commanderAura102Config   `json:"commander_aura102"`
	GatePolicy               gatePolicy86Config       `json:"gate_policy86"`
	RulerChildren            rulerChildrenConfig      `json:"ruler_children"`
	CityUpgradeCosts         [3]int                   `json:"city_upgrade_costs29"`
	OfficeRanking27          bool                     `json:"office_ranking27"`
	DistrictRanking27        bool                     `json:"district_ranking27"`
	GovernorRanking27        bool                     `json:"governor_ranking27"`
	Version                  int                      `json:"version"`

	Domestic                bool         `json:"domestic"`
	RegionSync              bool         `json:"region_sync"`
	RegionSyncPct           int          `json:"region_sync_pct"`
	IncomeRework            bool         `json:"income_rework"`
	MoneyAbility            int          `json:"money_ability"`
	FoodAbility             int          `json:"food_ability"`
	RecruitAbility          int          `json:"recruit_ability"`
	RegionBasePct           int          `json:"region_base_pct"`
	RegionAbilityPct        int          `json:"region_ability_pct"`
	RecruitRegionCoverage   bool         `json:"recruit_region_coverage"`
	RecruitRegionOfficer    bool         `json:"recruit_region_officer"`
	RecruitRegionAbility    int          `json:"recruit_region_ability"`
	RecruitBaseMobilizePct  int          `json:"recruit_base_mobilize_pct"`
	RecruitRegionBonusPct   int          `json:"recruit_region_bonus_pct"`
	CreditRate              bool         `json:"credit_rate"`
	CreditRatePct           int          `json:"credit_rate_pct"`
	RegionCreditPct         int          `json:"region_credit_pct"`
	GovernorAssigned        bool         `json:"governor_assigned"`
	RewardRule              bool         `json:"reward_rule"`
	RewardCost              int          `json:"reward_cost"`
	RewardCredit            int          `json:"reward_credit"`
	HireLimitShared         bool         `json:"hire_limit_shared"`
	FiefMultiplier          bool         `json:"fief_multiplier"`
	PlayerFiefPct           int          `json:"player_fief_pct"`
	AIFiefPct               int          `json:"ai_fief_pct"`
	FactionIncomeMultiplier bool         `json:"faction_income_multiplier"`
	PlayerMoneyPct          int          `json:"player_money_pct"`
	AIMoneyPct              int          `json:"ai_money_pct"`
	PlayerFoodPct           int          `json:"player_food_pct"`
	AIFoodPct               int          `json:"ai_food_pct"`
	PlayerRecruitPct        int          `json:"player_recruit_pct"`
	AIRecruitPct            int          `json:"ai_recruit_pct"`
	Cohort                  cohortConfig `json:"cohort_stability"`
	DirectControlPenalty    bool         `json:"direct_control_penalty"`
	DirectControlMinPct     int          `json:"direct_control_min_pct"`
	GovernanceEfficiency    bool         `json:"governance_efficiency"`
	GovernancePlayer        bool         `json:"governance_player"`
	GovernanceAI            bool         `json:"governance_ai"`
	GovernanceMain          bool         `json:"governance_main"`
	GovernanceAdd           int          `json:"governance_add,omitempty"`
	GovernanceMinPct        int          `json:"governance_min_pct,omitempty"`
	GovernanceMaxPct        int          `json:"governance_max_pct,omitempty"`
	GovernancePlayerAdd     int          `json:"governance_player_add"`
	GovernancePlayerMinPct  int          `json:"governance_player_min_pct"`
	GovernancePlayerMaxPct  int          `json:"governance_player_max_pct"`
	GovernanceAIAdd         int          `json:"governance_ai_add"`
	GovernanceAIMinPct      int          `json:"governance_ai_min_pct"`
	GovernanceAIMaxPct      int          `json:"governance_ai_max_pct"`
	MilitaryEfficiency      bool         `json:"military_efficiency"`
	MilitaryPlayer          bool         `json:"military_player"`
	MilitaryAI              bool         `json:"military_ai"`
	MilitaryMain            bool         `json:"military_main"`
	MilitaryAdd             int          `json:"military_add,omitempty"`
	MilitaryMinPct          int          `json:"military_min_pct,omitempty"`
	MilitaryMaxPct          int          `json:"military_max_pct,omitempty"`
	MilitaryPlayerAdd       int          `json:"military_player_add"`
	MilitaryPlayerMinPct    int          `json:"military_player_min_pct"`
	MilitaryPlayerMaxPct    int          `json:"military_player_max_pct"`
	MilitaryAIAdd           int          `json:"military_ai_add"`
	MilitaryAIMinPct        int          `json:"military_ai_min_pct"`
	MilitaryAIMaxPct        int          `json:"military_ai_max_pct"`
	ExpertRules             bool         `json:"expert_rules"`
	CoopSupplyOverride10    bool         `json:"coop_supply_override10"`
	ExpertTacticDamagePct   int          `json:"expert_tactic_damage_pct"`
	ExpertCoopTacticPct     int          `json:"expert_coop_tactic_pct"`
	ExpertCoopEffectPct     int          `json:"expert_coop_effect_pct"`
	ExpertSupplyCutPct      int          `json:"expert_supply_cut_pct"`
	ExpertSupplyAbnormalPct int          `json:"expert_supply_abnormal_pct"`
	ExpertFireDamagePct     int          `json:"expert_fire_damage_pct"`
	ExpertIntelPlayerPct    int          `json:"expert_intel_player_pct"`
	ExpertIntelAIPct        int          `json:"expert_intel_ai_pct"`
	ExpertFileRulesEnabled  bool         `json:"expert_file_rules_enabled"`
	ExpertFileForceCustom   bool         `json:"expert_file_force_custom"`
	ExpertDifficultyProfile int          `json:"expert_difficulty_profile"`
	ExpertFileRuleValues    []int        `json:"expert_file_rule_values,omitempty"`
	BuffMax                 bool         `json:"buff_max"`

	BattleDamage          bool   `json:"battle_damage"`
	BattleArmyArmyPct     int    `json:"battle_army_army_pct"`
	BattleCityArmyPct     int    `json:"battle_city_army_pct"`
	BattleArmyCityPct     int    `json:"battle_army_city_pct"`
	BattleMainAttackPct   int    `json:"battle_main_attack_pct"`
	BattleMainReceivedPct int    `json:"battle_main_received_pct"`
	MapDuelLimit          int    `json:"map_duel_limit"`
	CityCapEnabled        bool   `json:"city_cap_enabled"`
	CityCapMoney          [4]int `json:"city_cap_money"`
	CityCapFood           [4]int `json:"city_cap_food"`
	CityCapTroops         [4]int `json:"city_cap_troops"`

	TacticSuccess       bool `json:"tactic_success"`
	TacticBasePct       int  `json:"tactic_base_pct"`
	TacticSlopePer10Pct int  `json:"tactic_slope_per10_pct"`
	TacticMinPct        int  `json:"tactic_min_pct"`
	TacticMaxPct        int  `json:"tactic_max_pct"`

	TerrainAdapt      bool `json:"terrain_adapt"`
	TerrainAbilityPct int  `json:"terrain_ability_pct"`
	TerrainMovePct    int  `json:"terrain_move_pct"`

	PlayerFocus        bool                `json:"player_focus"`
	PlayerFocusMode    int                 `json:"player_focus_mode"`
	PlayerFocusPct     int                 `json:"player_focus_pct"`
	PlayerFocusMinRank int                 `json:"player_focus_min_rank"`
	Rebellion          bool                `json:"rebellion"`
	RebellionRiskPct   int                 `json:"rebellion_risk_pct"`
	PoliticalRules     PoliticalRuleConfig `json:"political_rules"`

	Retreat              bool `json:"retreat"`
	RetreatThreshold     int  `json:"retreat_threshold"`
	RetreatRadius        int  `json:"retreat_radius"`
	RetreatDefenseRadius int  `json:"retreat_defense_radius"`

	Train       bool `json:"train"`
	TrainTarget int  `json:"train_target"`

	Diplomacy          bool `json:"diplomacy"`
	DiplomacyProactive bool `json:"diplomacy_proactive"`
	DiplomacyUnlock    bool `json:"diplomacy_unlock"`
	DiplomacyPragmatic bool `json:"diplomacy_pragmatic"`
	DiplomacyDynamic   bool `json:"diplomacy_dynamic"`
	DiplomacyThreat    bool `json:"diplomacy_threat"`
	DiplomacyAnnul     bool `json:"diplomacy_annul"`
	DiplomacyLock      int  `json:"diplomacy_lock"`
	DiplomacyMemory    int  `json:"diplomacy_memory"`
}

func requireRange(name string, v, min, max int) error {
	if v < min || v > max {
		return fmt.Errorf("%s必须在 %d～%d 之间", name, min, max)
	}
	return nil
}

func validateSavedDefaults(d savedDefaults) error {
	if d.Version >= 61 {
		if e := d.DuelProbability.validate(); e != nil {
			return e
		}
	}
	if d.Version >= 60 {
		if e := d.CaptureIntel.validate(); e != nil {
			return e
		}
	}
	if d.Version >= 58 {
		if e := d.RecruitRank.validate(); e != nil {
			return e
		}
	}
	if d.Version >= 51 {
		if err := d.GatePolicy.validate(); err != nil {
			return err
		}
	}
	if e := validateRulerChildrenConfig(d.RulerChildren); e != nil {
		return e
	}
	for _, cost := range normalizeCity29Costs(d.CityUpgradeCosts) {
		if cost < 1 || cost > 500000000 {
			return fmt.Errorf("扩建费用必须为1～500000000")
		}
	}

	if d.Version >= 44 {
		if e := validateCohortConfig(d.Cohort); e != nil {
			return e
		}
	}

	if d.Version < 1 || d.Version > savedDefaultsCurrentVersion {
		return fmt.Errorf("默认设置文件版本不支持：%d", d.Version)
	}
	if d.Version == 1 {
		d.RegionBasePct = 50
		d.RegionAbilityPct = 500
	}
	for _, x := range []struct {
		name        string
		v, min, max int
	}{
		{"区域三项共同成长倍率", d.RegionSyncPct, 0, 200},
		{"金钱收入能力", d.MoneyAbility, 0, 4},
		{"兵粮收入能力", d.FoodAbility, 0, 4},
		{"都市募兵能力", d.RecruitAbility, 0, 4},
		{"区域基础核心收入", d.RegionBasePct, 1, 500},
		{"区域担当官能力贡献", d.RegionAbilityPct, 0, 5000},
		{"区域士兵收入担当能力", d.RecruitRegionAbility, 0, 4},
		{"无人担当基础动员率", d.RecruitBaseMobilizePct, 0, 100},
		{"区域担当官能力权重", d.RecruitRegionBonusPct, 0, 200},
		{"功劳获取倍率", d.CreditRatePct, 0, 500},
		{"区域发展功劳倍率", d.RegionCreditPct, 0, 500},
		{"行赏花费", d.RewardCost, 0, 1000000},
		{"行赏功劳", d.RewardCredit, 0, 1000000},
		{"玩家府效果倍率", d.PlayerFiefPct, 0, 500},
		{"电脑府效果倍率", d.AIFiefPct, 0, 500},
		{"玩家金钱基础倍率", d.PlayerMoneyPct, 0, 500},
		{"电脑金钱基础倍率", d.AIMoneyPct, 0, 500},
		{"玩家兵粮基础倍率", d.PlayerFoodPct, 0, 500},
		{"电脑兵粮基础倍率", d.AIFoodPct, 0, 500},
		{"玩家募兵基础倍率", d.PlayerRecruitPct, 0, 500},
		{"电脑募兵基础倍率", d.AIRecruitPct, 0, 500},
		{"直辖超限系数下限", d.DirectControlMinPct, 0, 100},
		{"玩家治理效率能力加值", d.GovernancePlayerAdd, 0, 200},
		{"玩家治理效率下限", d.GovernancePlayerMinPct, 0, 300},
		{"玩家治理效率上限", d.GovernancePlayerMaxPct, 0, 300},
		{"AI治理效率能力加值", d.GovernanceAIAdd, 0, 200},
		{"AI治理效率下限", d.GovernanceAIMinPct, 0, 300},
		{"AI治理效率上限", d.GovernanceAIMaxPct, 0, 300},
		{"玩家军事效率能力加值", d.MilitaryPlayerAdd, 0, 200},
		{"玩家军事效率下限", d.MilitaryPlayerMinPct, 0, 300},
		{"玩家军事效率上限", d.MilitaryPlayerMaxPct, 0, 300},
		{"AI军事效率能力加值", d.MilitaryAIAdd, 0, 200},
		{"AI军事效率下限", d.MilitaryAIMinPct, 0, 300},
		{"AI军事效率上限", d.MilitaryAIMaxPct, 0, 300},
		{"战法伤害倍率", d.ExpertTacticDamagePct, 0, 500},
		{"合作战法发动率", d.ExpertCoopTacticPct, 0, 500},
		{"合作攻防加成", d.ExpertCoopEffectPct, 0, 500},
		{"断粮士气下降倍率", d.ExpertSupplyCutPct, 0, 500},
		{"断粮异常时间倍率", d.ExpertSupplyAbnormalPct, 0, 500},
		{"燃烧伤害倍率", d.ExpertFireDamagePct, 0, 500},
		{"火烧人口损耗倍率", d.FirePopulationLossPct, 0, 100},
		{"玩家军情获得倍率", d.ExpertIntelPlayerPct, 0, 500},
		{"电脑军情获得倍率", d.ExpertIntelAIPct, 0, 500},
		{"部队→部队伤害倍率", d.BattleArmyArmyPct, 0, 500},
		{"城市/据点→部队伤害倍率", d.BattleCityArmyPct, 0, 500},
		{"部队→城市/据点守军伤害倍率", d.BattleArmyCityPct, 0, 500},
		{"玩家主军团造成伤害倍率", d.BattleMainAttackPct, 0, 500},
		{"玩家主军团受到兵力伤害倍率", d.BattleMainReceivedPct, 0, 500},
		{"大地图单次进行单挑上限", d.MapDuelLimit, 1, 10},
		{"战法基准成功率", d.TacticBasePct, 0, 100},
		{"每10点能力差成功率修正", d.TacticSlopePer10Pct, 0, 100},
		{"战法最低成功率", d.TacticMinPct, 0, 100},
		{"战法最高成功率", d.TacticMaxPct, 0, 100},
		{"战法暴击概率倍率", d.CriticalRatePct, 0, 900},
		{"长蛇/四夷能力倍率", d.TerrainAbilityPct, 0, 500},
		{"长蛇/四夷移动倍率", d.TerrainMovePct, 0, 500},
		{"AI玩家战略模式", d.PlayerFocusMode, 1, 3},
		{"AI玩家战略关注度", d.PlayerFocusPct, 0, 80},
		{"AI玩家最低战略排名", d.PlayerFocusMinRank, 1, 5},
		{"AI势力叛乱倍率", d.RebellionRiskPct, 0, 10000},
		{"动态撤退阈值", d.RetreatThreshold, 120, 250},
		{"动态撤退半径", d.RetreatRadius, 2, 12},
		{"守城豁免半径", d.RetreatDefenseRadius, 1, 12},
		{"训练士气目标", d.TrainTarget, 60, 100},
		{"主要目标保持天数", d.DiplomacyLock, 30, 360},
		{"外交失败记忆天数", d.DiplomacyMemory, 30, 360},
	} {
		if e := requireRange(x.name, x.v, x.min, x.max); e != nil {
			return e
		}
	}
	if d.Version >= 20 {
		if e := requireRange("专家模式难度", d.ExpertDifficultyProfile, 0, 4); e != nil {
			return e
		}
	} else if d.Version >= 19 {
		if e := requireRange("旧版剧本难度选择", d.ExpertDifficultyProfile, 0, 5); e != nil {
			return e
		}
	}
	if d.Version >= 17 && d.ExpertFileRulesEnabled {
		if len(d.ExpertFileRuleValues) != GAME_SETTING_PROFILE_COUNT {
			return fmt.Errorf("兼容规则数组必须包含%d项，当前%d项", GAME_SETTING_PROFILE_COUNT, len(d.ExpertFileRuleValues))
		}
	}
	if d.Version >= 22 {
		if e := validateCityCapProfiles(d.CityCapMoney, d.CityCapFood, d.CityCapTroops); e != nil {
			return e
		}
	}
	if d.GovernancePlayerMinPct > d.GovernancePlayerMaxPct || d.GovernanceAIMinPct > d.GovernanceAIMaxPct {
		return errors.New("治理效率玩家/AI公式下限不能高于各自上限")
	}
	if d.MilitaryPlayerMinPct > d.MilitaryPlayerMaxPct || d.MilitaryAIMinPct > d.MilitaryAIMaxPct {
		return errors.New("军事效率玩家/AI公式下限不能高于各自上限")
	}
	if d.TacticMinPct > d.TacticMaxPct {
		return errors.New("战法最低成功率不能高于最高成功率")
	}
	if e := validateSavedDefaultsPoliticalRules(d); e != nil {
		return e
	}
	if d.TacticBasePct < d.TacticMinPct || d.TacticBasePct > d.TacticMaxPct {
		return errors.New("战法基准成功率必须位于最低与最高成功率之间")
	}
	return nil
}

const GAME_SETTING_PROFILE_COUNT = 61

const CITY_CAP_MIN_EFFECTIVE = 1000

const CITY_CAP_MAX_EFFECTIVE = 500000000

var CITY_CAP_ORIGINAL_MONEY = [4]int{50000, 100000, 150000, 200000}

var CITY_CAP_ORIGINAL_FOOD = [4]int{100000, 200000, 300000, 400000}

var CITY_CAP_ORIGINAL_TROOPS = [4]int{50000, 70000, 100000, 150000}

func validateCityCapProfiles(money, food, troops [4]int) error {
	names := [4]string{"小城", "中城", "大城", "巨城"}
	for i := 0; i < 4; i++ {
		for _, x := range []struct {
			name string
			v    int
		}{{"金钱", money[i]}, {"兵粮", food[i]}, {"兵力", troops[i]}} {
			if x.v < CITY_CAP_MIN_EFFECTIVE || x.v > CITY_CAP_MAX_EFFECTIVE {
				return fmt.Errorf("%s%s上限必须在%d～%d之间", names[i], x.name, CITY_CAP_MIN_EFFECTIVE, CITY_CAP_MAX_EFFECTIVE)
			}
		}
	}
	return nil
}
