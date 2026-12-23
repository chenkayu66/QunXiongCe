package main

import (
	"math"
	"time"

	"qxc.local/community/weatherui"
)

var weatherAtmosphereKinds79 = [...]weatherui.Kind{weatherui.Fog, weatherui.Rain, weatherui.Snow}

// These seeds vary presentation particles only. They never query a game RNG
// or affect weather selection, visibility, troops, movement, fire or saves.
func weatherParticleUnit79(index, salt uint32) float64 {
	x := index*0x9e3779b9 + salt
	x = (x ^ (x >> 16)) * 0x7feb352d
	x = (x ^ (x >> 15)) * 0x846ca68b
	x ^= x >> 16
	return float64(x) / 4294967296
}

func weatherWrap79(v float64) float64 { return v - math.Floor(v) }

// A bounded, renderer-neutral scene. Existing night art is unchanged.
// Fog uses denser neutral-color variants of the SAME four smoke masks.
func weatherAtmosphereScene79(kind weatherui.Kind, w, h float32, seconds float64, strength float32, nightPreset int) []weatherui.Command {
	return weatherAtmosphereScene95(kind, w, h, seconds, strength, nightPreset, defaultWeather77())
}

func weatherHeavySnow95(kind weatherui.Kind) bool {
	return kind == weatherui.Blizzard || kind == weatherui.BlizzardNight
}

func weatherAtmosphereScene95(kind weatherui.Kind, w, h float32, seconds float64, strength float32, nightPreset int, cfg weatherConfig77) []weatherui.Command {
	if w <= 0 || h <= 0 || strength <= 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return nil
	}
	strength = min(strength, 1)
	s := min(w/1920, h/1080)
	var out []weatherui.Command
	image := func(asset string, r weatherui.Rect, a float32) {
		out = append(out, weatherui.Command{Op: "image", Asset: asset, Rect: r, Opacity: min(a*strength, 1)})
	}
	fill := func(col [4]float32, alpha float32) {
		out = append(out, weatherui.Command{Op: "rect", Rect: weatherui.Rect{W: w, H: h}, Color: col, Opacity: alpha * strength})
	}
	switch kind {
	case weatherui.Night:
		moon, upper := weatherNightAlphas77(nightPreset)
		if moon > 0 {
			fill([4]float32{45.0 / 255, 75.0 / 255, 155.0 / 255, 1}, moon)
		}
		if upper > 0 {
			image("night_upper_glaze.png", weatherui.Rect{W: w, H: h * .30}, upper)
		}
		// weatherCorners77 includes strength itself; avoid multiplying twice.
		for _, m := range weatherCorners77(w, h, seconds, 1) {
			image(m.Asset, m.Rect, m.Opacity)
		}
	case weatherui.Fog:
		fill([4]float32{.79, .82, .78, 1}, .09)
		for i, key := range []string{"tl", "tr", "bl", "br"} {
			p := seconds*2*math.Pi/19 + float64(i)*1.37
			mw := w * float32(.58+.013*math.Sin(p))
			mh := h * float32(.55+.010*math.Sin(p+.72))
			x := w * float32(-.027+.009*math.Sin(p+.36))
			y := h * float32(-.025+.008*math.Sin(p+1.30))
			if key == "tr" || key == "br" {
				x = w - mw - x
			}
			if key == "bl" || key == "br" {
				y = h - mh - y
			}
			image("fog_mist_"+key+"79.png", weatherui.Rect{X: x, Y: y, W: mw, H: mh}, float32(.97+.025*math.Sin(p+.9)))
		}
	case weatherui.Rain, weatherui.Blizzard, weatherui.BlizzardNight:
		count := 170
		if weatherSnowW3(kind) {
			count = 190 * max(0, min(300, cfg.BlizzardDensityPct)) / 100
			seconds *= float64(max(25, min(300, cfg.BlizzardSpeedPct))) / 100
			if count == 0 {
				return nil
			}
			out = make([]weatherui.Command, 0, count+1)
			fill([4]float32{.87, .90, .92, 1}, .035)
		} else {
			out = make([]weatherui.Command, 0, count+1)
			fill([4]float32{.39, .46, .52, 1}, .045)
		}
		// Constant counts are also constant at different monitor DPI settings.
		// Speeds and sizes scale with the same single DIP conversion as the HUD.
		for i := 0; i < count; i++ {
			index := uint32(i + 1)
			a, b, depth := weatherParticleUnit79(index, 0x31a3), weatherParticleUnit79(index, 0x7129), weatherParticleUnit79(index, 0xac53)
			var r weatherui.Rect
			if kind == weatherui.Rain {
				length := (24 + 22*float32(depth)) * s
				speed := float64(s) * (580 + 390*depth)
				r.W, r.H = (4.8+2.5*float32(depth))*s, length
				r.X = float32(weatherWrap79(a-seconds*speed*.09/float64(w+40*s)))*(w+40*s) - 20*s
				r.Y = float32(weatherWrap79(b+seconds*speed/float64(h+2*length)))*(h+2*length) - length
				image("rain_streak79.png", r, .46+.34*float32(depth))
			} else {
				size := (4.5 + 8.5*float32(depth)) * s
				speed := float64(s) * (24 + 57*depth)
				drift := math.Sin(seconds*(.32+.18*depth)+a*math.Pi*2) * float64(17*s)
				r.W, r.H = size, size
				r.X = float32(weatherWrap79(a+seconds*float64(8*s)/float64(w+40*s)))*(w+40*s) - 20*s + float32(drift)
				r.Y = float32(weatherWrap79(b+seconds*speed/float64(h+2*size)))*(h+2*size) - size
				image("snow_flake79.png", r, .52+.35*float32(depth))
			}
		}
	}
	return out
}

func (d *weatherDriver77) atmosphereScene79(w, h float32, now time.Time, nightPreset int) []weatherui.Command {
	if !d.Ready {
		return nil
	}
	seconds := now.Sub(d.Clock).Seconds()
	out := weatherAtmosphereScene79(weatherui.Night, w, h, seconds, d.Night.Value(now), nightPreset)
	for i, kind := range weatherAtmosphereKinds79 {
		if kind == weatherui.Snow {
			current := d.Controller.Frame(now, false).State.Kind
			if weatherSnowW3(current) {
				kind = current
			}
		}
		layer := weatherAtmosphereScene95(kind, w, h, seconds, d.Atmosphere79[i].Value(now), nightPreset, d.Config)
		if len(layer) == 0 {
			continue
		}
		if len(out) == 0 {
			out = layer
		} else {
			out = append(out, layer...)
		}
	}
	return out
}
