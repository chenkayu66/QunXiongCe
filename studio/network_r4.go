// 群雄策 3.17 共事与人物支持度。只接收已整理的成员资料。
package main

type networkPerson74 struct {
	ID, Father, Mother, Spouse, Sworn uint16
	Affinity                          byte
	Likes, Dislikes                   [8]uint16
}

func networkContains74(ids [8]uint16, id uint16) bool {
	for _, x := range ids {
		if id != 0 && x == id {
			return true
		}
	}
	return false
}
func networkDistance74(a, b byte) int {
	d := int(a) - int(b)
	if d < 0 {
		d = -d
	}
	if 150-d < d {
		d = 150 - d
	}
	if d > 75 {
		d = 75
	}
	return d
}
func networkStrong74(a, b networkPerson74) bool {
	if a.ID == 0 || b.ID == 0 || a.ID == b.ID {
		return false
	}
	return a.Father == b.ID || a.Mother == b.ID || b.Father == a.ID || b.Mother == a.ID ||
		a.Spouse == b.ID || b.Spouse == a.ID || a.Sworn != 0 && a.Sworn == b.Sworn
}
func networkPersonSupport74(member, leader networkPerson74, months int) uint32 {
	if member.ID == 0 || leader.ID == 0 || member.ID == leader.ID {
		return 0
	}
	return networkRelationship74(months, networkContains74(member.Likes, leader.ID), networkStrong74(member, leader), networkContains74(member.Dislikes, leader.ID), networkDistance74(member.Affinity, leader.Affinity))
}

func networkCowork74(m int) int {
	if m < 6 {
		return 0
	}
	if m < 12 {
		return 6
	}
	if m < 24 {
		return 14
	}
	if m < 48 {
		return 24
	}
	return 38
}
func networkRelationship74(months int, liked, strong, disliked bool, distance int) uint32 {
	if disliked {
		return 0
	}
	rel := 0
	if strong {
		rel = 80
	} else if liked {
		rel = 60
	}
	co := networkCowork74(months)
	if rel == 0 && co == 0 {
		return 0
	}
	aff := 10 - distance/4
	if aff < -10 {
		aff = -10
	}
	if aff > 10 {
		aff = 10
	}
	v := rel + co + aff
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return uint32(v)
}
func networkScore74(sum uint32) uint32 {
	return uint32(uint64(sum) * 100 / (uint64(sum) + 1000))
}
func networkScoreBP74(sum uint32) uint32 {
	return uint32(uint64(sum) * 10000 / (uint64(sum) + 1000))
}

type cohortRow struct {
	Leader                   uint16
	Count, Sum               uint32
	StabilityBP              uint32
	Military, Governance     uint16
	MilitaryBP, GovernanceBP uint16
}

func finishCohortRow(r *cohortRow, c cohortConfig) {
	if r.Count == 0 {
		return
	}
	r.StabilityBP = networkScoreBP74(r.Sum)
	// 最终收益以基点计，百分数旧字段保持为零。
	r.Military, r.Governance = 0, 0
	r.MilitaryBP = uint16(uint64(r.StabilityBP) * uint64(c.Military[4]) / 100)
	r.GovernanceBP = uint16(uint64(r.StabilityBP) * uint64(c.Governance[4]) / 100)
}
