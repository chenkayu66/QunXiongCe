package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"qxc.local/community/rules"
)

type rosterEntry struct {
	rules.Officer
	Born    int
	Ageless bool
}
type study struct {
	Cohort     *cohortCase
	Year       int
	Candidates []rosterEntry
	City       *rules.StaffCity
	Mode       rules.OfficeMode
	Alliance   *rules.Alliance
	Garrison   *rules.Garrison
}
type studyResult struct {
	Cohort         *cohortResult
	Officers       []rules.Officer
	Ranks          []rules.OfficeRank
	Posts          *rules.StaffChoice
	RecruitAbility int
	UseAge         bool
	Treaty         *rules.AllianceResult
	Mobilize       *rules.Budget
}

// 一次计算一份独立的用户快照。明确拒绝拼错的字段，避免悄悄使用零值。
func decide(d savedDefaults, b json.RawMessage) (studyResult, error) {
	var x study
	var r studyResult
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if e := dec.Decode(&x); e != nil {
		return r, e
	}
	if dec.Decode(new(any)) != io.EOF {
		return r, errors.New("请只提交一份试算输入")
	}
	if len(x.Candidates) == 0 && x.Alliance == nil && x.Garrison == nil && x.Cohort == nil {
		return r, errors.New("至少提供一组武将、结盟、班底或守备输入")
	}
	if x.Year < 0 || x.Year > 349 {
		return r, errors.New("年份应为 1 至 349，或填 0 跳过年龄计算")
	}
	r.UseAge = x.Year > 0 && !d.AgeAbilitiesDisabled
	r.RecruitAbility = d.RecruitAbility
	for _, p := range x.Candidates {
		if p.Born < 0 || p.Born > 349 || r.UseAge && p.Born > x.Year && !p.Ageless {
			return r, errors.New("请核对武将生年")
		}
		r.Officers = append(r.Officers, rules.AgeStats(p.Officer, x.Year, p.Born, p.Ageless || !r.UseAge || p.Born == 0))
	}
	var err error
	if r.Ranks, err = rules.RankOfficers(r.Officers, x.Mode); err != nil {
		return r, err
	}
	if x.Cohort != nil {
		value, e := simulateCohort(d.Cohort, *x.Cohort)
		if e != nil {
			return r, e
		}
		r.Cohort = &value
	}
	if x.City != nil {
		x.City.RecruitAbility = d.RecruitAbility
		value, e := rules.Staff(*x.City, r.Officers)
		if e != nil {
			return r, e
		}
		r.Posts = &value
	}
	if x.Alliance != nil {
		value, e := rules.EvaluateAlliance(*x.Alliance)
		if e != nil {
			return r, e
		}
		r.Treaty = &value
	}
	if x.Garrison != nil {
		value, e := rules.DefenseBudget(*x.Garrison)
		if e != nil {
			return r, e
		}
		r.Mobilize = &value
	}
	return r, nil
}
