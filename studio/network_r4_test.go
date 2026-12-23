package main

import "testing"

func TestUI74ContinuousCohortUsesSupportBreadth(t *testing.T) {
	c := defaultCohortConfig()
	one, fifty := cohortRow{Count: 1, Sum: 80}, cohortRow{Count: 50, Sum: 4000}
	finishCohortRow(&one, c)
	finishCohortRow(&fifty, c)
	if one.StabilityBP != 740 || one.MilitaryBP != 74 || fifty.StabilityBP != 8000 || fifty.MilitaryBP != 800 || fifty.GovernanceBP != 800 {
		t.Fatal(one, fifty)
	}
	if one.Military != 0 || fifty.Military != 0 {
		t.Fatal("basis points leaked into old percentage slots")
	}
	for sum := uint32(0); sum <= 600000; sum++ {
		r := cohortRow{Count: 6000, Sum: sum}
		finishCohortRow(&r, c)
		if r.MilitaryBP > 1000 || r.GovernanceBP > 1000 {
			t.Fatal("default cap exceeded", sum, r)
		}
		if sum > 0 && networkScoreBP74(sum) < networkScoreBP74(sum-1) {
			t.Fatal("larger breadth reduced score", sum)
		}
	}
	c.Military[4], c.Governance[4] = 7, 0
	finishCohortRow(&fifty, c)
	if fifty.MilitaryBP != 560 || fifty.GovernanceBP != 0 {
		t.Fatal("custom maximum or explicit zero lost", fifty)
	}
}

func TestUI74IncomingRelationsAndNativeStrongKinds(t *testing.T) {
	a, b := networkPerson74{ID: 1}, networkPerson74{ID: 2}
	if networkPersonSupport74(a, b, 0) != 0 {
		t.Fatal("affinity alone created a tie")
	}
	b.Likes[0] = a.ID
	if networkPersonSupport74(a, b, 0) != 0 {
		t.Fatal("leader liking subordinate counted as incoming support")
	}
	a.Likes[0] = b.ID
	if networkPersonSupport74(a, b, 0) != 70 {
		t.Fatal("subordinate incoming like absent")
	}
	a.Father = b.ID
	if networkPersonSupport74(a, b, 48) != 100 {
		t.Fatal("strong plus cowork clamp failed")
	}
	a.Dislikes[0] = b.ID
	if networkPersonSupport74(a, b, 48) != 0 {
		t.Fatal("explicit dislike did not remove supporting tie")
	}
	for _, f := range []func(*networkPerson74, *networkPerson74){func(a, b *networkPerson74) { a.Father = b.ID }, func(a, b *networkPerson74) { a.Mother = b.ID }, func(a, b *networkPerson74) { a.Spouse = b.ID }, func(a, b *networkPerson74) { a.Sworn = 40; b.Sworn = 40 }} {
		a, b = networkPerson74{ID: 1}, networkPerson74{ID: 2}
		f(&a, &b)
		if !networkStrong74(a, b) || !networkStrong74(b, a) {
			t.Fatal("strong wrapper symmetry lost", a, b)
		}
	}
	if networkStrong74(a, a) {
		t.Fatal("self counted")
	}
}

func TestSupportScope(t *testing.T) {
	cfg := defaultCohortConfig()
	cfg.Main = false
	q := cohortCase{Player: true, LeaderAffinity: 70, Members: []relation{{24, 82, "like", false}, {48, 70, "sworn", false}, {6, 110, "none", false}}}
	r, e := simulateCohort(cfg, q)
	if e != nil || r.Total != 197 || r.Support[0] != 91 || r.Support[1] != 100 || r.Support[2] != 6 || !r.Applies || r.MilitaryBP == 0 {
		t.Fatal(r, e)
	}
	q.Main = true
	s, e := simulateCohort(cfg, q)
	if e != nil || s.StabilityBP != r.StabilityBP || s.Applies || s.MilitaryBP != 0 || s.GovernanceBP != 0 {
		t.Fatal(s, e)
	}
	q.Members[0].Dislike = true
	r, e = simulateCohort(cfg, q)
	if e != nil || r.Support[0] != 0 {
		t.Fatal(r, e)
	}
	q.Members[0].Affinity = 151
	if _, e := simulateCohort(cfg, q); e == nil {
		t.Fatal("相性无效")
	}
}
