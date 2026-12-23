// 群雄策 R4 天气参数校验，选自 source/UI/weather_rules_w1.go。
package main

import (
	"encoding/json"
)

type weatherRulesW1 struct {
	Probability               [4]int `json:"probabilityPercent"` // fog, night, rain, snow; clear is remainder
	Duration                  [5]int `json:"durationTurns"`      // clear, fog, night, rain, snow; one turn=10 game days
	Version                   int    `json:"version"`
	HeavySnowProbability      int    `json:"heavySnowProbabilityPercent"`
	HeavySnowDuration         int    `json:"heavySnowDurationTurns"`
	SnowMoveReduction         int    `json:"snowMoveReductionPercent"`
	HeavySnowMoveReduction    int    `json:"heavySnowMoveReductionPercent"`
	SnowNightProbability      int    `json:"snowNightProbabilityPercent"`
	HeavySnowNightProbability int    `json:"heavySnowNightProbabilityPercent"`
}

func defaultWeatherRulesW1() weatherRulesW1 {
	return weatherRulesW1{Probability: [4]int{20, 20, 20, 50}, Duration: [5]int{3, 3, 3, 3, 3}, Version: 3, HeavySnowProbability: 20, HeavySnowDuration: 3, SnowMoveReduction: 20, HeavySnowMoveReduction: 20, SnowNightProbability: 50, HeavySnowNightProbability: 50}
}
func (r *weatherRulesW1) UnmarshalJSON(b []byte) error {
	type raw weatherRulesW1
	v := raw{}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*r = weatherRulesW1(v)
	r.sanitize()
	return nil
}
func (r *weatherRulesW1) sanitize() {
	if r.Duration == [5]int{} {
		*r = defaultWeatherRulesW1()
		return
	}
	if r.Version < 3 {
		if r.Probability == [4]int{4, 4, 5, 2} {
			r.Probability = [4]int{20, 20, 20, 50}
			r.HeavySnowProbability = 20
		}
		r.Version = 3
		r.HeavySnowDuration = r.Duration[4]
		r.SnowMoveReduction = 20
		r.HeavySnowMoveReduction = 20
		r.SnowNightProbability = 50
		r.HeavySnowNightProbability = 50
	}
	total := 0
	for i, v := range r.Probability {
		r.Probability[i] = max(0, min(v, 100))
		if i < 3 {
			total += r.Probability[i]
		}
	}
	if total > 100 {
		for i := 0; i < 3; i++ {
			r.Probability[i] = defaultWeatherRulesW1().Probability[i]
		}
	}
	for i, v := range r.Duration {
		r.Duration[i] = max(2, min(v, 30))
	}
	r.HeavySnowProbability = max(0, min(r.HeavySnowProbability, 100-r.Probability[3]))
	r.HeavySnowDuration = max(2, min(r.HeavySnowDuration, 30))
	r.SnowMoveReduction = max(0, min(r.SnowMoveReduction, 90))
	r.HeavySnowMoveReduction = max(0, min(r.HeavySnowMoveReduction, 90))
	r.SnowNightProbability = max(0, min(r.SnowNightProbability, 100))
	r.HeavySnowNightProbability = max(0, min(r.HeavySnowNightProbability, 100))
}
