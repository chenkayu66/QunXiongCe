package main

import (
	"math"
	"qxc.local/community/weatherui"
	"time"
)

// 离线输入。时间和强度由调用者提供，不启动原宿主。
type weatherConfig77 struct{ BlizzardSpeedPct, BlizzardDensityPct int }

func defaultWeather77() weatherConfig77 { return weatherConfig77{100, 100} }

type level float32

func (l level) Value(time.Time) float32 { return float32(l) }

type inputController struct{ state weatherui.Kind }
type snapshot struct{ State struct{ Kind weatherui.Kind } }

func (c inputController) Frame(time.Time, bool) (s snapshot) { s.State.Kind = c.state; return }

type weatherDriver77 struct {
	Ready        bool
	Clock        time.Time
	Night        level
	Controller   inputController
	Atmosphere79 [3]level
	Config       weatherConfig77
}
type weatherMist77 struct {
	Asset   string
	Rect    weatherui.Rect
	Opacity float32
}

func weatherCorners77(w, h float32, seconds float64, strength float32) []weatherMist77 {
	if w <= 0 || h <= 0 || strength <= 0 {
		return nil
	}
	strength = min(strength, 1)
	out := make([]weatherMist77, 0, 4)
	for i, key := range []string{"tl", "tr", "bl", "br"} {
		p := seconds*2*math.Pi/16 + float64(i)*1.37
		mw := w * float32(.34+.010*math.Sin(p))
		mh := h * float32(.30+.009*math.Sin(p+.72))
		x := w * float32(-.019+.008*math.Sin(p+.36))
		y := h * float32(-.018+.007*math.Sin(p+1.30))
		if key == "tr" || key == "br" {
			x = w - mw - x
		}
		if key == "bl" || key == "br" {
			y = h - mh - y
		}
		out = append(out, weatherMist77{"night_mist_" + key + ".png", weatherui.Rect{X: x, Y: y, W: mw, H: mh}, strength * float32(.92+.04*math.Sin(p+.9))})
	}
	return out
}
func weatherNightAlphas77(preset int) (float32, float32) {
	switch preset {
	case 1:
		return .18, .12
	case 2:
		return 0, 0
	default:
		return .30, .20
	}
}
func weatherSnowW3(k weatherui.Kind) bool {
	return k == weatherui.Snow || k == weatherui.Blizzard || k == weatherui.SnowNight || k == weatherui.BlizzardNight
}
