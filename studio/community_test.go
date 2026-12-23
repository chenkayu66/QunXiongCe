package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestOriginalPanel(t *testing.T) {
	for _, height := range []int{600, 900, 1200} {
		x, _, err := process(request{Operation: "panel", View: viewOptions{Height: height}, WithUI: true})
		if err != nil {
			t.Fatal(err)
		}
		view := x.(panelView)
		seen := map[string]bool{}
		if len(view.Items) != 539 || len(view.Hints) != 539 {
			t.Fatal(len(view.Items), len(view.Hints))
		}
		for _, group := range view.Groups {
			for _, p := range group.Pages {
				if len(p) == 0 || len(p) > 8 {
					t.Fatal(group.Section, len(p))
				}
				for _, k := range p {
					if seen[k] || view.Hints[k].Label == "" {
						t.Fatal(k)
					}
					seen[k] = true
				}
			}
		}
		for _, p := range view.Items {
			if !seen[p.ID] {
				t.Fatal("分组漏项", p.ID)
			}
		}
		if !view.Hints[ageToggleParameterAGP1].Reverse {
			t.Fatal("年龄显示开关应与配置中的禁用值相反")
		}
		if view.Hints["settings.recruit.ability"].Choices[3] != "政治" {
			t.Fatal("能力名称缺失")
		}
		hit, e := searchPanel(view.Items, "电脑金钱基础倍率")
		if e != nil || len(hit) < 1 || hit[0] != "settings.ai.money.pct" {
			t.Fatal(hit, e)
		}
	}
}
func TestOverlayAllFields(t *testing.T) {
	entries, _, e := displayItems(overlayDefaults, nil)
	if e != nil || len(entries) != 45 {
		t.Fatal(len(entries), e)
	}
	for _, p := range entries {
		var next any
		if p.Type == "bool" {
			next = !p.Current.(bool)
		} else {
			n := p.Current.(int)
			if n == *p.Max {
				n--
			} else {
				n++
			}
			next = n
		}
		raw, _ := json.Marshal(next)
		_, out, e := displayItems(overlayDefaults, edits{p.ID: raw})
		if e != nil {
			t.Fatal(p.ID, e)
		}
		result, _, e := displayItems(out, nil)
		if e != nil || len(result) != len(entries) {
			t.Fatal(p.ID, len(result), e)
		}
		for i, q := range result {
			want := entries[i].Current
			if q.ID == p.ID {
				want = next
			}
			if q.Current != want {
				t.Fatal(p.ID, q.ID, q.Current, want)
			}
		}
	}
}
func TestOverlayChangesAndLimits(t *testing.T) {
	if _, _, e := displayItems(overlayDefaults, patch("{\"overlay.weather.rules.probabilityPercent.0\":85}")); e != nil {
		t.Fatal("85 + 15 + 0 恰好为 100，应允许", e)
	}
	for _, raw := range []string{
		"{\"overlay.weather.rules.probabilityPercent.3\":99}",
		"{\"overlay.weather.rules.probabilityPercent.0\":86}",
		"{\"overlay.sfxVolume\":101}",
		"{\"overlay.showOverlay\":1}",
		"{\"overlay.unknown\":1}",
	} {
		if _, _, e := displayItems(overlayDefaults, patch(raw)); e == nil {
			t.Fatal(raw)
		}
	}
	delta := patch("{\"overlay.sfxVolume\":7,\"overlay.weather.audio.rainPercent\":44,\"settings.ai.money.pct\":270}")
	if _, _, e := process(request{Operation: "export", Changes: delta}); e == nil {
		t.Fatal("不应给没有界面设置的方案添加字段")
	}
	_, out, e := process(request{WithUI: true, Operation: "export", Changes: delta})
	if e != nil {
		t.Fatal(e)
	}
	setting, display, e := unpack(out)
	if e != nil {
		t.Fatal(e)
	}
	data, _, e := displayItems(display, nil)
	if e != nil || len(data) != 45 {
		t.Fatal(e)
	}
	check := map[string]any{}
	for _, q := range data {
		check[q.ID] = q.Current
	}
	if check["overlay.sfxVolume"] != 7 || check["overlay.weather.audio.rainPercent"] != 44 || bytes.Equal(setting, baseline) {
		t.Fatal("未写入预期值")
	}
	withUnknown := []byte("{\"sfxVolume\":0.3,\"unknown\":{\"key\":9007199254740993}}")
	_, out, e = displayItems(withUnknown, patch("{\"overlay.sfxVolume\":9}"))
	if e != nil || !bytes.Contains(out, []byte("9007199254740993")) {
		t.Fatal(string(out), e)
	}
	_, b, e := displayItems(withUnknown, nil)
	if e != nil || !bytes.Equal(b, withUnknown) {
		t.Fatal("未改动时须保持原字节")
	}
}
func TestStudyAndSettings(t *testing.T) {
	x := request{Operation: "study", Study: demonstration}
	a, _, e := process(x)
	if e != nil {
		t.Fatal(e)
	}
	r := a.(studyResult)
	if !r.UseAge || !r.Posts.Demand || r.Posts.Recruit != 2 || r.Posts.Training != 1 || r.Posts.Domestic != 3 || r.Treaty.Penalty != 35 || r.Treaty.Roll != 32 || r.Mobilize.Available != 12000 || r.Ranks[0].ID != 3 {
		t.Fatal(r)
	}
	x.Changes = patch("{\"settings.personnel.age.disable\":true,\"settings.recruit.ability\":3}")
	b, _, e := process(x)
	if e != nil {
		t.Fatal(e)
	}
	second := b.(studyResult)
	if second.UseAge || second.RecruitAbility != 3 || second.Officers[0].Strength != 84 || reflect.DeepEqual(r.Officers, second.Officers) {
		t.Fatal(second)
	}
	for _, bad := range []string{"null", "{}", "{} {}", "{\"Unrecognized\":true}"} {
		x.Study = json.RawMessage(bad)
		if _, _, e = process(x); e == nil {
			t.Fatal(bad)
		}
	}
}
func TestSheetPatch(t *testing.T) {
	// 仅用于验证格式的手写输入。真实原表的可选测试见 TestOriginalSheets。
	s := "编号,名称,奖励数值,奖励类型\r\n"
	for i := 1; i <= 6; i++ {
		s += fmt.Sprintf("%d,记录%d,20,1\r\n", i, i)
	}
	data := encodeINI(s, true)
	v, out, err := openSheet(data, patch("{\"4.奖励类型\":2,\"1.奖励数值\":21,\"3.奖励数值\":20}"))
	if err != nil || len(v.Rows) != 6 {
		t.Fatal(err)
	}
	expected := encodeINI("编号,名称,奖励数值,奖励类型\r\n1,,21,\r\n4,,,2\r\n", true)
	if !bytes.Equal(out, expected) {
		t.Fatal("应只写变化的单元格并保留原表列位")
	}
	for _, d := range []string{"{\"4.奖励类型\":4}", "{\"2.奖励数值\":null}", "{\"01.奖励数值\":3}", "{\"7.奖励数值\":3}", "{\"1.名称\":1}"} {
		if _, _, err = openSheet(data, patch(d)); err == nil {
			t.Fatal(d)
		}
	}
	for _, bad := range [][]byte{[]byte(s), data[:len(data)-1], out, encodeINI(strings.Replace(s, "奖励数值,奖励类型", "奖励类型,奖励数值", 1), true), encodeINI(strings.Replace(s, "2,记录2", "1,记录2", 1), true), encodeINI(strings.Replace(s, "20,1", "20,", 1), true)} {
		if _, _, err = openSheet(bad, nil); err == nil {
			t.Fatal("不应接收异常或不完整的表格")
		}
	}
}
func TestOriginalSheets(t *testing.T) {
	dir := os.Getenv("QXC_SHEETS")
	if dir == "" {
		t.Skip("设置 QXC_SHEETS 后，在自有的导出表目录测试")
	}
	paths, e := filepath.Glob(filepath.Join(dir, "*-export.csv"))
	if e != nil || len(paths) == 0 {
		t.Fatal(len(paths), e)
	}
	seen := map[string]bool{}
	tested := 0
	for _, path := range paths {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		table, _, e := openSheet(b, nil)
		if e != nil {
			t.Fatal(filepath.Base(path), e)
		}
		if seen[table.Title] {
			continue
		}
		seen[table.Title] = true
		changes := edits{}
		for i, col := range table.Fields {
			next := col.Min
			if table.Rows[0][i+2] == fmt.Sprint(next) {
				next++
			}
			changes["1."+col.Name] = json.RawMessage(fmt.Sprint(next))
			tested++
		}
		_, out, e := openSheet(b, changes)
		if e != nil || len(out) == 0 {
			t.Fatal(table.Title, e)
		}
	}
	t.Logf("已测 %d 类表、%d 个可改列", len(seen), tested)
}
func TestWorkbenchFiles(t *testing.T) {
	const host = "127.0.0.1:9321"
	for _, p := range []string{"/", "/theme.css", "/workbench.js", "/study.json", "/unknown"} {
		w := httptest.NewRecorder()
		handler(host)(w, httptest.NewRequest("GET", "http://"+host+p, nil))
		if p == "/unknown" {
			if w.Code != 404 {
				t.Fatal(w.Code)
			}
			continue
		}
		if w.Code != 200 || w.Body.Len() < 200 || w.Header().Get("Content-Type") == "" {
			t.Fatal(p)
		}
	}
}
