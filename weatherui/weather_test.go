package weatherui

import (
	"testing"
	"time"
)

func TestTransitionsAndQuietRestore(t *testing.T) {
	var c Controller
	n := time.Unix(100, 0)
	apply := func(s Snapshot) {
		t.Helper()
		if _, err := c.Apply(s, n); err != nil {
			t.Fatal(err)
		}
	}
	apply(Snapshot{true, Clear, 1, 1, Sync})
	if c.Frame(n, false).Animating {
		t.Fatal("initial sync announced")
	}
	apply(Snapshot{true, Fog, 1, 2, Advance})
	if f := c.Frame(n.Add(time.Second), false); !f.Animating || f.State.Kind != Fog || f.Alpha != 1 {
		t.Fatalf("fog transition: %+v", f)
	}
	n = n.Add(100 * time.Millisecond)
	apply(Snapshot{true, Night, 1, 3, Advance})
	if f := c.Frame(n.Add(100*time.Millisecond), false); f.State.Kind != Night || f.Progress > .04 {
		t.Fatalf("new weather failed to replace old notice: %+v", f)
	}
	apply(Snapshot{true, Rain, 2, 1, Restore})
	if c.Frame(n, false).Animating {
		t.Fatal("load announced")
	}
	if ok, err := c.Apply(Snapshot{true, Fog, 1, 99, Advance}, n); err != nil || ok {
		t.Fatal("previous session accepted")
	}
}

func TestDuplicateStaleAndConflictingRevisions(t *testing.T) {
	var c Controller
	n := time.Unix(0, 0)
	s := Snapshot{true, Clear, 1, 10, Sync}
	c.Apply(s, n)
	s = Snapshot{true, Fog, 1, 11, Advance}
	c.Apply(s, n)
	if changed, err := c.Apply(s, n.Add(time.Second)); changed || err != nil {
		t.Fatal("duplicate accepted")
	}
	if f := c.Frame(n.Add(time.Second), false); f.Progress < .30 {
		t.Fatal("duplicate restarted notice")
	}
	if changed, err := c.Apply(Snapshot{true, Clear, 1, 10, Advance}, n); changed || err != nil {
		t.Fatal("stale accepted")
	}
	if _, err := c.Apply(Snapshot{true, Snow, 1, 11, Advance}, n); err == nil {
		t.Fatal("conflicting revision accepted")
	}
	if c.Frame(n, false).State.Kind != Fog {
		t.Fatal("conflict changed committed state")
	}
}

func TestInvalidStatesAndDisable(t *testing.T) {
	var c Controller
	n := time.Unix(0, 0)
	for _, s := range []Snapshot{{true, Kind("hail"), 1, 1, Sync}, {true, Clear, 0, 1, Sync}, {true, Clear, 1, 1, Reason("other")}} {
		if _, err := c.Apply(s, n); err == nil {
			t.Fatalf("invalid snapshot accepted: %+v", s)
		}
	}
	c.Apply(Snapshot{true, Rain, 1, 1, Sync}, n)
	c.Apply(Snapshot{true, Fog, 1, 2, Advance}, n)
	c.Apply(Snapshot{false, Fog, 1, 3, Setting}, n)
	if len(Scene(c.Frame(n, false), 1920, 1080, 1, -1, false)) != 0 {
		t.Fatal("disabled UI visible")
	}
	c.Apply(Snapshot{true, Fog, 1, 4, Setting}, n)
	if c.Frame(n, false).Animating {
		t.Fatal("enable announced a weather change")
	}
}

func TestDisconnectReset(t *testing.T) {
	var c Controller
	n := time.Unix(0, 0)
	c.Apply(Snapshot{true, Rain, 5, 10, Sync}, n)
	c.Reset()
	if len(Scene(c.Frame(n, false), 1920, 1080, 1, -1, false)) != 0 {
		t.Fatal("disconnected UI stayed visible")
	}
	if ok, err := c.Apply(Snapshot{true, Fog, 1, 1, Sync}, n); !ok || err != nil {
		t.Fatal("fresh connection rejected")
	}
	if c.Frame(n, false).Animating {
		t.Fatal("fresh connection animated")
	}
}

func TestAnimationWindowAndReducedMotion(t *testing.T) {
	var c Controller
	n := time.Unix(0, 0)
	c.Apply(Snapshot{true, Clear, 1, 1, Sync}, n)
	c.Apply(Snapshot{true, Snow, 1, 2, Advance}, n)
	if c.Frame(n.Add(-time.Millisecond), false).Animating {
		t.Fatal("negative clock rendered")
	}
	if c.Frame(n, false).Alpha != 0 {
		t.Fatal("fade started opaque")
	}
	if c.Frame(n.Add(Duration), false).Animating {
		t.Fatal("expired notice shown")
	}
	f := c.Frame(n.Add(120*time.Millisecond), true)
	if f.OffsetY != 0 || f.Alpha != .5 {
		t.Fatalf("reduced motion: %+v", f)
	}
	if len(Scene(f, 1920, 1080, 1, -1, true)) >= len(Scene(f, 1920, 1080, 1, -1, false)) {
		t.Fatal("reduced motion retained particles")
	}
}

func TestViewportAndAllWeatherResources(t *testing.T) {
	for _, wh := range [][2]float32{{1280, 720}, {1920, 1080}, {2560, 1440}, {3440, 1440}, {400, 300}} {
		l := Arrange(wh[0], wh[1], 1, -1)
		if !l.Visible || l.Bar.X < 0 || l.Bar.X+l.Bar.W > wh[0] || l.Notice.X < 0 || l.Notice.X+l.Notice.W > wh[0] {
			t.Fatalf("layout escapes viewport: %+v", l)
		}
	}
	l := Arrange(400, 300, 1, -1)
	if l.Notice.Y <= l.Bar.Y+l.Bar.H {
		t.Fatal("narrow notice did not move below")
	}
	if Arrange(200, 100, 1, -1).Visible {
		t.Fatal("impossible viewport drawn")
	}
	for _, k := range []Kind{Clear, Fog, Night, Rain, Snow} {
		cmds := Scene(Frame{State: Snapshot{true, k, 1, 1, Sync}}, 1920, 1080, 1, -1, false)
		if len(cmds) != 5 || cmds[3].Asset == "" || cmds[4].Asset != cmds[3].Asset || cmds[2].Text == "" {
			t.Fatalf("missing weather resources: %s", k)
		}
	}
}
