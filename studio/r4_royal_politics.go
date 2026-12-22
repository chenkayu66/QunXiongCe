// 群雄策 3.17 R4 · 选自 source/Engine/royal_politics.go，仅保留离线声明。
package main

const royalTierNone = uint32(0)

const royalTierCore = uint32(1)

const royalTierNear = uint32(2)

const royalTierOrdinary = uint32(3)

const royalTierDistant = uint32(4)

func royalTierFromKinshipClass(k uint32) uint32 {
	switch k {
	case 1, 2:
		return royalTierCore
	case 3, 4:
		return royalTierNear
	case 5:
		return royalTierOrdinary
	case 6, 7, 8:
		return royalTierDistant
	default:
		return royalTierNone
	}
}

func royalTierName(tier uint32) string {
	switch tier {
	case royalTierCore:
		return "ROYAL_CORE / 核心宗室"
	case royalTierNear:
		return "ROYAL_NEAR / 近支宗室"
	case royalTierOrdinary:
		return "ROYAL_ORDINARY / 普通宗室"
	case royalTierDistant:
		return "ROYAL_DISTANT / 较远明确宗室"
	default:
		return "ROYAL_NONE / 无明确宗室证据"
	}
}

func royalTierReason(k uint32) string {
	switch k {
	case 1:
		return "父母↔子女"
	case 2:
		return "兄弟姐妹/共享父母引用"
	case 3:
		return "祖父母↔孙辈"
	case 4:
		return "叔伯姑舅姨↔侄甥"
	case 5:
		return "共同祖父母近支堂/表亲"
	case 6:
		return "三代以上明确直系"
	case 7:
		return "更远共同祖先"
	case 8:
		return "EA同宗/宗族键一致但当前已证亲缘图无法安全解析距离"
	default:
		return "EA不同且无EC/EE祖先路径/共同祖先"
	}
}

func royalEffectiveBonus(base, pct int) int {
	if base <= 0 || pct <= 0 {
		return 0
	}

	return base * pct / 100
}

func royalWindowPct(days uint32, active bool, win1, win2, earlyPct, latePct int) int {
	if !active || win1 < 0 || win2 < win1 || int(days) > win2 {
		return 100
	}
	if int(days) <= win1 {
		return earlyPct
	}
	return latePct
}

func legitimacy45ResponseActive(force, oldRuler, newRuler, kin, start, day uint32, window int) bool {
	return force > 0 && force < 52 && oldRuler > 0 && oldRuler <= 6000 && newRuler > 0 && newRuler <= 6000 && oldRuler != newRuler && kin == 0 && start > 0 && day >= start && window >= 0 && uint64(day-start) <= uint64(window)
}
