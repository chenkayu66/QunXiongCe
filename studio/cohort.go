package main

import "errors"

// 一个成员对应一段已确认的共事履历。关系视角为成员指向都督。
type relation struct {
	Months, Affinity int
	Bond             string
	Dislike          bool
}
type cohortCase struct {
	Player, Main   bool
	LeaderAffinity int
	Members        []relation
}
type cohortResult struct {
	Support                  []uint32
	Total, StabilityBP       uint32
	MilitaryBP, GovernanceBP uint16
	Applies                  bool
}

func simulateCohort(c cohortConfig, q cohortCase) (cohortResult, error) {
	var out cohortResult
	if e := validateCohortConfig(c); e != nil {
		return out, e
	}
	if len(q.Members) > 5999 || q.LeaderAffinity < 0 || q.LeaderAffinity > 150 {
		return out, errors.New("请检查班底人数和都督相性")
	}
	row := cohortRow{Leader: 1}
	for i, r := range q.Members {
		if r.Months < 0 || r.Months > 255 || r.Affinity < 0 || r.Affinity > 150 {
			return out, errors.New("共事月份应在 0 至 255 之间，相性应在 0 至 150 之间")
		}
		leader := networkPerson74{ID: 1, Affinity: byte(q.LeaderAffinity)}
		member := networkPerson74{ID: uint16(i + 2), Affinity: byte(r.Affinity)}
		switch r.Bond {
		case "", "none":
		case "like":
			member.Likes[0] = leader.ID
		case "parent":
			member.Father = leader.ID
		case "spouse":
			member.Spouse = leader.ID
		case "sworn":
			leader.Sworn = 1
			member.Sworn = 1
		default:
			return out, errors.New("未知人物关系")
		}
		if r.Dislike {
			member.Dislikes[0] = leader.ID
		}
		s := networkPersonSupport74(member, leader, r.Months)
		out.Support = append(out.Support, s)
		row.Count++
		row.Sum += s
	}
	finishCohortRow(&row, c)
	out.Total = row.Sum
	out.StabilityBP = row.StabilityBP
	out.Applies = c.Enabled && (!q.Main || c.Main) && (q.Player && c.Player || !q.Player && c.AI)
	if out.Applies {
		out.MilitaryBP = row.MilitaryBP
		out.GovernanceBP = row.GovernanceBP
	}
	return out, nil
}
