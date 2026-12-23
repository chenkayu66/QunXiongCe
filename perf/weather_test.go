package main

import (
	"qxc.local/community/weatherui"
	"reflect"
	"testing"
	"time"
)

var output []weatherui.Command

func frameInput(k weatherui.Kind, density int) weatherDriver77 {
	d := weatherDriver77{Ready: true, Clock: time.Unix(0, 0), Controller: inputController{k}, Config: weatherConfig77{200, density}}
	if k == weatherui.Rain {
		d.Atmosphere79[1] = 1
	} else {
		d.Atmosphere79[2] = 1
	}
	return d
}
func TestFrameParity(t *testing.T) {
	for _, k := range []weatherui.Kind{weatherui.Rain, weatherui.Blizzard, weatherui.BlizzardNight, weatherui.Snow, weatherui.Clear} {
		for _, density := range []int{0, 100, 255, 300} {
			for _, mix := range []bool{false, true} {
				d := frameInput(k, density)
				if mix {
					d.Night = .5
					d.Atmosphere79[0] = .3
					d.Atmosphere79[1] = .4
				}
				for i := 0; i < 6; i++ {
					now := d.Clock.Add(time.Duration(i) * 317 * time.Millisecond)
					a := d.originalFrame(1920, 1080, now, i%3)
					b := d.atmosphereScene79(1920, 1080, now, i%3)
					if !reflect.DeepEqual(a, b) {
						t.Fatalf("%v %d %v %d", k, density, mix, i)
					}
				}
			}
		}
	}
}
func BenchmarkWeather(b *testing.B) {
	for _, k := range []weatherui.Kind{weatherui.Rain, weatherui.Blizzard} {
		d := frameInput(k, 255)
		for _, v := range []struct {
			name string
			fn   func(float32, float32, time.Time, int) []weatherui.Command
		}{{"R4", d.originalFrame}, {"Candidate", d.atmosphereScene79}} {
			b.Run(string(k)+"/"+v.name, func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					output = v.fn(1920, 1080, d.Clock.Add(time.Duration(i)*16*time.Millisecond), 0)
				}
			})
		}
	}
}
