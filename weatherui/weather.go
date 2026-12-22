// Package weatherui is an independent presentation component.
// It neither reads game memory nor decides weather or combat rules.
package weatherui

import (
	"errors"
	"math"
	"time"
)

type Kind string

const (
	Clear         Kind = "clear"
	Fog           Kind = "fog"
	Night         Kind = "night"
	Rain          Kind = "rain"
	Snow          Kind = "snow"
	Blizzard      Kind = "blizzard"
	SnowNight     Kind = "snow_night"
	BlizzardNight Kind = "blizzard_night"
)

type Reason string

const (
	Sync    Reason = "sync"
	Advance Reason = "advance"
	Restore Reason = "restore"
	Setting Reason = "setting"
)

// Session increases on new game, load game, or a replacement core connection.
// Revision increases for each committed weather/settings change within Session.
// Disabled snapshots hide the entire component; no imaginary sunny fallback.
type Snapshot struct {
	Enabled  bool   `json:"enabled"`
	Kind     Kind   `json:"kind"`
	Session  uint64 `json:"session"`
	Revision uint64 `json:"revision"`
	Reason   Reason `json:"reason"`
}

type Definition struct{ Label, Notice, Asset string }

func Define(kind Kind) (Definition, bool) {
	switch kind {
	case Clear:
		return Definition{"晴天", "天晴了", "weather_clear.png"}, true
	case Fog:
		return Definition{"雾天", "起雾了", "weather_fog.png"}, true
	case Night:
		return Definition{"夜晚", "天黑了", "weather_night.png"}, true
	case Rain:
		return Definition{"雨天", "下雨了", "weather_rain.png"}, true
	case Snow:
		return Definition{"雪天", "下雪了", "weather_snow.png"}, true
	case Blizzard:
		return Definition{"大雪", "下大雪了", "weather_snow.png"}, true
	case SnowNight:
		return Definition{"夜雪", "入夜下雪了", "weather_snow.png"}, true
	case BlizzardNight:
		return Definition{"夜大雪", "入夜下大雪了", "weather_snow.png"}, true
	default:
		return Definition{}, false
	}
}

const Duration = 3200 * time.Millisecond
const fadeIn = 240 * time.Millisecond
const fadeOut = 600 * time.Millisecond

type Controller struct {
	state       Snapshot
	initialized bool
	animated    bool
	started     time.Time
}

// Reset hides all presentation state when the core disconnects or leaves a game.
// The transport owner must discard pending snapshots from the old connection.
func (c *Controller) Reset() { *c = Controller{} }

// Apply runs on the UI's owning thread. Feed immutable, committed snapshots.
// Callers must not share this controller concurrently without synchronization.
// Only a real weather advance can create an announcement. Load/initial sync is quiet.
func (c *Controller) Apply(s Snapshot, now time.Time) (bool, error) {
	if s.Session == 0 {
		return false, errors.New("weather: session must be positive")
	}
	if s.Reason != Sync && s.Reason != Advance && s.Reason != Restore && s.Reason != Setting {
		return false, errors.New("weather: unknown snapshot reason")
	}
	if s.Enabled {
		if _, ok := Define(s.Kind); !ok {
			return false, errors.New("weather: unknown kind")
		}
	}
	if c.initialized {
		if s.Session < c.state.Session || (s.Session == c.state.Session && s.Revision < c.state.Revision) {
			return false, nil
		}
		if s.Session == c.state.Session && s.Revision == c.state.Revision {
			if s.Enabled != c.state.Enabled || (s.Enabled && s.Kind != c.state.Kind) {
				return false, errors.New("weather: conflicting revision")
			}
			return false, nil
		}
	}
	quiet := !c.initialized || s.Session != c.state.Session || !c.state.Enabled || !s.Enabled || s.Reason != Advance
	changedKind := s.Kind != c.state.Kind
	if quiet {
		c.animated = false
	} else if changedKind {
		c.animated = true
		c.started = now
	}
	c.state = s
	c.initialized = true
	return true, nil
}

type Frame struct {
	State     Snapshot `json:"state"`
	Animating bool     `json:"animating"`
	Alpha     float32  `json:"alpha"`
	Progress  float32  `json:"progress"`
	OffsetY   float32  `json:"offset_y"`
}

// The game calendar governs mechanics. time.Time only governs this short UI animation.
func (c *Controller) Frame(now time.Time, reducedMotion bool) Frame {
	f := Frame{State: c.state}
	if !c.initialized || !c.state.Enabled || !c.animated {
		return f
	}
	d := now.Sub(c.started)
	if d < 0 || d >= Duration {
		return f
	}
	f.Animating = true
	f.Progress = float32(float64(d) / float64(Duration))
	a := 1.0
	if d < fadeIn {
		a = float64(d) / float64(fadeIn)
	}
	if d > Duration-fadeOut {
		a = float64(Duration-d) / float64(fadeOut)
	}
	f.Alpha = float32(a)
	if !reducedMotion {
		f.OffsetY = -5 * (1 - float32(math.Min(1, float64(d)/float64(fadeIn))))
	}
	return f
}

type Rect struct{ X, Y, W, H float32 }
type Command struct {
	Op      string     `json:"op"`
	Rect    Rect       `json:"rect"`
	Asset   string     `json:"asset,omitempty"`
	Text    string     `json:"text,omitempty"`
	Size    float32    `json:"size,omitempty"`
	Color   [4]float32 `json:"color"`
	Opacity float32    `json:"opacity"`
	Bold    bool       `json:"bold,omitempty"`
}

type Layout struct {
	Bar, Notice, SideBadge Rect
	Visible                bool
}

// Inputs are DIPs, never physical pixels. The caller applies display DPI once.
// The bar is 224x48 DIPs. A narrow viewport moves the announcement below it.
func Arrange(width, height, scale, top float32) Layout {
	if scale <= 0 {
		scale = 1
	}
	if top < 0 {
		top = 18
	}
	w, h := 224*scale, 48*scale
	if width < w+32*scale || height < top+h+16*scale {
		return Layout{}
	}
	l := Layout{Bar: Rect{(width - w) / 2, top, w, h}, Visible: true}
	l.Notice = Rect{l.Bar.X - 180*scale, top + 2*scale, 168 * scale, 44 * scale}
	if l.Notice.X < 16*scale {
		l.Notice.X = l.Bar.X + (w-168*scale)/2
		l.Notice.Y = top + h + 8*scale
	}
	if l.Notice.Y+l.Notice.H > height-8*scale {
		l.Notice = Rect{}
	}
	// Independent right-hand badge, below the native top toolbar/list reference.
	// Short close-up canvases omit it; the game viewport shows it.
	if width >= 600*scale && height >= 320*scale {
		l.SideBadge = Rect{width - 56*scale, 226 * scale, 38 * scale, 38 * scale}
	}
	return l
}

// Scene is a small renderer-neutral draw list. Images are external assets.
func Scene(f Frame, width, height, scale, top float32, reducedMotion bool) []Command {
	if !f.State.Enabled {
		return nil
	}
	d, ok := Define(f.State.Kind)
	if !ok {
		return nil
	}
	if scale <= 0 {
		scale = 1
	}
	l := Arrange(width, height, scale, top)
	if !l.Visible {
		return nil
	}
	cmds := make([]Command, 0, 16)
	img := func(asset string, r Rect, a float32) {
		cmds = append(cmds, Command{Op: "image", Asset: asset, Rect: r, Opacity: a})
	}
	text := func(s string, r Rect, size float32, col [4]float32, a float32) {
		cmds = append(cmds, Command{Op: "text", Text: s, Rect: r, Size: size, Color: col, Opacity: a, Bold: true})
	}
	ellipse := func(r Rect, col [4]float32, a float32) {
		cmds = append(cmds, Command{Op: "ellipse", Rect: r, Color: col, Opacity: a})
	}
	rect := func(r Rect, col [4]float32, a float32) {
		cmds = append(cmds, Command{Op: "rect", Rect: r, Color: col, Opacity: a})
	}
	b := l.Bar
	if f.Animating && !reducedMotion {
		ellipse(Rect{b.X + 171*scale, b.Y - 2*scale, 52 * scale, 52 * scale}, [4]float32{.93, .79, .48, 1}, f.Alpha*.09)
	}
	img("weather_bar.png", b, 1)
	text("天气", Rect{b.X + 10*scale, b.Y + 4*scale, 54 * scale, 38 * scale}, 18*scale, [4]float32{.94, .86, .68, 1}, 1)
	text(d.Label, Rect{b.X + 82*scale, b.Y + 4*scale, 82 * scale, 38 * scale}, 20*scale, [4]float32{.24, .15, .10, 1}, 1)
	img(d.Asset, Rect{b.X + 178*scale, b.Y + 5*scale, 38 * scale, 38 * scale}, 1)
	if l.SideBadge.W != 0 {
		img(d.Asset, l.SideBadge, 1)
	}
	if !f.Animating || l.Notice.W == 0 {
		return cmds
	}
	n := l.Notice
	n.Y += f.OffsetY * scale
	img("weather_notice.png", n, f.Alpha)
	if !reducedMotion {
		for i := 0; i < 4; i++ {
			x := n.X + (58+float32(i)*23)*scale
			y := n.Y + (8+float32(i%2)*5)*scale
			col := [4]float32{.90, .91, .85, 1}
			switch f.State.Kind {
			case Fog:
				ellipse(Rect{x + f.Progress*8*scale, y, (22 + float32(i%2)*4) * scale, 2 * scale}, col, f.Alpha*.18)
			case Rain:
				rect(Rect{x, y + f.Progress*7*scale, 1 * scale, 5 * scale}, [4]float32{.64, .78, .81, 1}, f.Alpha*.40)
			case Snow:
				ellipse(Rect{x + f.Progress*3*scale, y + f.Progress*5*scale, 2.5 * scale, 2.5 * scale}, col, f.Alpha*.65)
			case Night:
				ellipse(Rect{x, y, 1.8 * scale, 1.8 * scale}, [4]float32{.94, .88, .70, 1}, f.Alpha*.65)
			case Clear:
				ellipse(Rect{x, y, 2 * scale, 2 * scale}, [4]float32{.96, .78, .43, 1}, f.Alpha*.42)
			}
		}
	}
	img(d.Asset, Rect{n.X + 10*scale, n.Y + 8*scale, 28 * scale, 28 * scale}, f.Alpha)
	text(d.Notice, Rect{n.X + 51*scale, n.Y + 4*scale, 103 * scale, 36 * scale}, 18*scale, [4]float32{.97, .90, .72, 1}, f.Alpha)
	return cmds
}
