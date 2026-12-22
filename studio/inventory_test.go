package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestInventory(t *testing.T) {
	list, e := items(baseline)
	if e != nil {
		t.Fatal(e)
	}
	stat := map[string]int{}
	changes := edits{}
	for _, x := range list {
		stat[x.Category]++
		if x.ApplyMode == "fixed" {
			continue
		}
		if _, ok := changes[x.ID]; ok {
			t.Fatal("重复", x.ID)
		}
		changes[x.ID], _ = json.Marshal(x.Current)
	}
	if len(list) != 494 || len(changes) != 485 {
		t.Fatal(stat, len(changes))
	}
	b, e := apply(baseline, changes)
	if e != nil {
		t.Fatal(e)
	}
	var old, now any
	json.Unmarshal(baseline, &old)
	json.Unmarshal(b, &now)
	if !reflect.DeepEqual(old, now) {
		t.Fatal("unchanged data drifted")
	}
	t.Log(stat)
}
func patch(s string) edits {
	var d edits
	if e := json.Unmarshal([]byte(s), &d); e != nil {
		panic(e)
	}
	return d
}
func TestRoundTrip(t *testing.T) {
	original := bytes.Replace(baseline, []byte("{"), []byte(`{"unknown":{"keep":9007199254740993},`), 1)
	front := []byte(`{"uiScale":1.25}`)
	file, e := pack(original, front)
	if e != nil {
		t.Fatal(e)
	}
	_, out, e := process(request{Operation: "export", File: file, Changes: patch(`{"settings.ai.siege_only":false,"settings.ai.money.pct":280,"settings.diplomacy.memory":70,"global.independence_rate_pct":12,"settings.recruit.rank.none":35,"settings.military.ai.min.pct":130,"settings.military.ai.max.pct":145}`)})
	if e != nil {
		t.Fatal(e)
	}
	b, extra, e := unpack(out)
	if e != nil || !bytes.Equal(extra, front) || !bytes.Contains(b, []byte("9007199254740993")) {
		t.Fatal("round trip", e)
	}
	d, e := decode(b)
	if e != nil || d.AIMoneyPct != 280 || d.AISiegeOnly || d.DiplomacyMemory != 70 || d.RebellionRiskPct != 12 || d.RecruitRank.LimitsWan[8] != 35 || d.PoliticalRules.Values["global.independence_rate_pct"] != 12 {
		t.Fatal(e)
	}
}
func TestReject(t *testing.T) {
	for _, s := range []string{`{"settings.ruler_children.check_now":true}`, `{"settings.train.target":20}`, `{"unknown":1}`, `{"settings.ai.money.pct":501}`, `{"settings.ai.siege_only":null}`, `{"settings.military.ai.min.pct":300}`, `{"settings.ai.siege_only":0}`, `{"settings.tactic.min.pct":100}`, `{"settings.diplomacy.memory":1.5}`} {
		if _, e := apply(baseline, patch(s)); e == nil {
			t.Error(s)
		}
	}
	if _, e := decode([]byte(`{"version":62,"political_rules":{"version":20}}`)); e == nil {
		t.Fatal("partial profile")
	}
}
func TestArchiveLimits(t *testing.T) {
	for _, kind := range []string{"scenario", "duplicate", "oversize", "deploy"} {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		w, _ := z.Create("manifest.json")
		fmt.Fprintf(w, `{"format":"CKYAI_BUNDLE","version":1,"has_scenario":%t,"auto_apply_scenario":false}`, kind == "deploy")
		w, _ = z.Create("settings.json")
		w.Write(baseline)
		switch kind {
		case "scenario":
			z.Create("scenario.s14")
		case "duplicate":
			z.Create("settings.json")
		case "oversize":
			w, _ = z.Create("overlay.json")
			w.Write(bytes.Repeat([]byte(" "), 3<<20))
		}
		z.Close()
		if _, _, e := unpack(b.Bytes()); e == nil {
			t.Fatal(kind)
		}
	}
}
func TestTraits(t *testing.T) {
	for _, wide := range []bool{false, true} {
		s := "[CKY]\r\nSchemaVersion=1\r\n[Personality.1]\r\nName=示例\r\nEffect1=1101\r\nValue1= 20\r\nCondition1=3\r\nOther=kept\r\n"
		b := encodeINI(s, wide)
		_, result, e := traits(b, patch(`{"trait.1.1":-20}`))
		if e != nil || !bytes.Equal(result, encodeINI(strings.Replace(s, " 20", " -20", 1), wide)) {
			t.Fatal("ini round trip", e)
		}
		if _, _, e = traits(b, patch(`{"trait.1.1":101}`)); e == nil {
			t.Fatal("out of range")
		}
	}
}
func TestPolicy(t *testing.T) {
	if formation(true, true, true, true, 0) != 1 || formation(true, false, false, true, 0) != 5 || formation(false, false, false, false, -1) != 0 || formation(false, false, false, false, 10) != 2 || formation(false, false, false, false, 11) != 7 {
		t.Fatal("ACT1")
	}
	if cooldown(1, 2, 2, true, 0, 179) != 1 || cooldown(1, 2, 2, true, 0, 180) != 0 || cooldown(1, 2, 3, true, 0, 0) != 0 || cooldown(46, 2, 2, true, 0, 1) != 0 {
		t.Fatal("DL3")
	}
	if royalEffectiveBonus(9, 50) != 4 || royalWindowPct(21, true, 10, 20, 150, 125) != 100 || royalWindowPct(10, true, 10, 20, 150, 125) != 150 {
		t.Fatal("royal")
	}
	c := defaultRecruitRankJRC1()
	if recruitRankJRC1Boundary(50000, 10000, 145000, 9, c) != 15000 {
		t.Fatal("recruit")
	}
}
func TestLocalEditor(t *testing.T) {
	const host = "127.0.0.1:7310"
	for _, op := range []string{"open", "preview", "export", "denied"} {
		req := httptest.NewRequest("POST", "http://"+host+"/edit", strings.NewReader(fmt.Sprintf(`{"Operation":"%s","Example":{"Rank":1,"Ability":97},"Changes":{"settings.tactic.critical.rate_pct":100}}`, op)))
		req.Header.Set("Content-Type", "application/json")
		if op != "denied" {
			req.Header.Set("Origin", "http://"+host)
		}
		w := httptest.NewRecorder()
		handler(host)(w, req)
		if op == "denied" {
			if w.Code != 403 {
				t.Fatal("origin")
			}
			continue
		}
		if w.Code != 200 {
			t.Fatal(w.Body.String())
		}
		switch op {
		case "open":
			if !strings.Contains(w.Body.String(), "settings.ai.money.pct") {
				t.Fatal("registry")
			}
		case "export":
			if _, _, e := unpack(w.Body.Bytes()); e != nil {
				t.Fatal(e)
			}
		case "preview":
			if !strings.Contains(w.Body.String(), "970") {
				t.Fatal(w.Body.String())
			}
		}
	}
}
func TestOptionalOriginal(t *testing.T) {
	file := os.Getenv("QXC_REFERENCE")
	if file == "" {
		t.Skip("set QXC_REFERENCE to the original default profile")
	}
	b, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	_, out, e := process(request{Operation: "export", File: b, Changes: patch(`{"settings.ai.money.pct":261}`)})
	if e != nil {
		t.Fatal(e)
	}
	orig, front, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	after, overlay, e := unpack(out)
	if e != nil || !bytes.Equal(front, overlay) {
		t.Fatal(e)
	}
	var a, c map[string]any
	json.Unmarshal(orig, &a)
	json.Unmarshal(after, &c)
	a["ai_money_pct"] = float64(261)
	if !reflect.DeepEqual(a, c) {
		t.Fatal("unrelated fields changed")
	}
}

// Exercise every writable switch independently. Try both directions when
// a cross-field constraint rules out one of the adjacent integers.
func TestEveryEditableField(t *testing.T) {
	if testing.Short() {
		t.Skip("full registry sweep")
	}
	all, e := items(baseline)
	if e != nil {
		t.Fatal(e)
	}
	n := 0
	for _, item := range all {
		if item.ApplyMode == "fixed" {
			continue
		}
		var tries []any
		switch v := item.Current.(type) {
		case bool:
			tries = []any{!v}
		case int:
			tries = []any{v + 1, v - 1}
		default:
			t.Fatalf("%s %T", item.ID, item.Current)
		}
		var failures []string
		for _, v := range tries {
			raw, _ := json.Marshal(v)
			_, e := apply(baseline, edits{item.ID: raw})
			if e == nil {
				n++
				break
			}
			failures = append(failures, e.Error())
		}
		if len(failures) == len(tries) {
			t.Errorf("%s %v", item.ID, failures)
		}
	}
	t.Logf("verified %d distinct changes", n)
}
