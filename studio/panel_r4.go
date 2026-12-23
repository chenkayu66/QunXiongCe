// 群雄策原版面板的独立布局与搜索。源自 source/UI/unified_ui_phase1_windows.go。
package main

import (
	"sort"
	"strings"
)

type RectF struct{ Left, Top, Right, Bottom float32 }
type engineRegistryParameter = parameterRegistryItem

type phase11ParamControl struct {
	Param  engineRegistryParameter
	Row    RectF
	Minus  RectF
	Plus   RectF
	Value  RectF
	Toggle RectF
	Reset  RectF
	Help   RectF
}

type phase11SectionCard struct {
	Name     string
	Rect     RectF
	Controls []phase11ParamControl
}

type phase12SectionChip struct {
	Name string
	Rect RectF
}

type phase12CategoryLayout struct {
	Sections     []string
	Chips        []phase12SectionChip
	Selected     int
	SelectedName string
	Parameters   []engineRegistryParameter
	Visible      []engineRegistryParameter
	Card         phase11SectionCard
	Prev         RectF
	Next         RectF
	Page         int
	PageCount    int
	RowsPerPage  int
	Summary      RectF
}

type phase13SearchResult struct {
	Param engineRegistryParameter
	Score int
	Rect  RectF
}

func phase12ChoiceText(p engineRegistryParameter, v int) (string, bool) {
	switch p.ID {
	case "control.factor.continuous":
		if v == 1 {
			return "已启用", true
		}
		return "待启用", true
	case "settings.money.ability", "settings.food.ability", "settings.recruit.ability", "settings.recruit.region.ability":
		names := []string{"统率", "武力", "智力", "政治", "魅力"}
		if v >= 0 && v < len(names) {
			return names[v], true
		}
	case "settings.player.focus.mode":
		names := map[int]string{1: "动态", 2: "前5", 3: "强制"}
		name, ok := names[v]
		return name, ok
	}
	return "", false
}

func phase11ParameterStep(p engineRegistryParameter) int {
	if p.Unit == "%" {
		return 5
	}
	return 1
}

func phase11ApplyLabel(p engineRegistryParameter) string {
	if p.RestartRequired {
		return "重启"
	}
	switch p.ApplyMode {
	case "fixed":
		return "固定"
	case "live", "live_reapply":
		return "实时"
	case "next_cycle":
		return "下周期"
	default:
		return "保存"
	}
}

func phase11CategorySubtitle(category string) string {
	switch category {
	case "人事":
		return "功劳、官职、地方政治、继承、宗室与人物响应统一在这里。"
	case "军事":
		return "战斗伤害、军团军事效率、战法、俘虏与军情、地形、撤退与训练参数。"
	case "外交":
		return "AI 战略外交、威胁、解盟复核与外交记忆参数。"
	case "内政":
		return "开发增长、收入、募兵、治理效率与城市容量设置。"
	}
	return "Parameter Registry"
}

func phase12SectionPriority(category, section string) int {
	orders := map[string][]string{
		"人事": {
			"功劳与行赏", "官职与任用", "官职与府效果", "地方政治系统",
			"地方政治 · 基础离心", "地方政治 · 任用不满", "地方政治 · 成事能力",
			"地方政治 · 政治资本", "地方政治 · 控制力", "地方政治 · 势力规模",
			"地方政治 · 成局条件", "地方政治 · 全局发生率",
			"继承与名分 · 继承危机", "继承与名分 · 拥立竞争", "继承与名分 · 宗室号召",
			"响应与跟随 · 武将/城市响应", "人物关系 · 共事履历",
		},
		"军事": {"战斗伤害", "军团军事效率", "委任部队操控", "战法", "俘虏与军情", "地形与阵型", "撤退", "训练", "AI战略关注", "单挑", "战斗状态"},
		"外交": {"外交AI与策略"},
		"内政": {"开发增长", "收入重构", "区域募兵", "势力收入倍率", "军团治理效率", "城市容量"},
	}
	for i, name := range orders[category] {
		if name == section {
			return i
		}
	}
	return 1000
}

func phase12CategorySections(category string, params []engineRegistryParameter) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range params {
		if p.Category != category || seen[p.Section] {
			continue
		}
		seen[p.Section] = true
		out = append(out, p.Section)
	}
	sort.SliceStable(out, func(i, j int) bool {
		pi := phase12SectionPriority(category, out[i])
		pj := phase12SectionPriority(category, out[j])
		if pi != pj {
			return pi < pj
		}
		return out[i] < out[j]
	})
	return out
}

func phase12SectionParameters(category, section string, params []engineRegistryParameter) []engineRegistryParameter {
	out := make([]engineRegistryParameter, 0)
	for _, p := range params {
		if p.Category == category && p.Section == section {
			out = append(out, p)
		}
	}
	return out
}

func phase12BuildCategoryLayout(w, h float32, category string, params []engineRegistryParameter, selected, page int) phase12CategoryLayout {
	layout := phase12CategoryLayout{}
	layout.Sections = phase12CategorySections(category, params)
	if len(layout.Sections) == 0 {
		return layout
	}
	if selected < 0 || selected >= len(layout.Sections) {
		selected = 0
	}
	layout.Selected = selected
	layout.SelectedName = layout.Sections[selected]
	layout.Parameters = phase12SectionParameters(category, layout.SelectedName, params)

	left := float32(258)
	right := w - 38
	chipTop := float32(244)
	const chipCols = 6
	chipGapX := float32(7)
	chipGapY := float32(6)
	chipH := float32(29)
	chipW := (right - left - chipGapX*float32(chipCols-1)) / chipCols
	for i, name := range layout.Sections {
		row, col := i/chipCols, i%chipCols
		x := left + float32(col)*(chipW+chipGapX)
		y := chipTop + float32(row)*(chipH+chipGapY)
		layout.Chips = append(layout.Chips, phase12SectionChip{Name: name, Rect: RectF{x, y, x + chipW, y + chipH}})
	}
	chipRows := (len(layout.Sections) + chipCols - 1) / chipCols
	listTop := chipTop + float32(chipRows)*(chipH+chipGapY) + 10
	availableH := h - listTop - 86
	rowH := float32(52)
	rowsPerPage := int(availableH / rowH)
	if rowsPerPage < 4 {
		rowsPerPage = 4
	}
	if rowsPerPage > 8 {
		rowsPerPage = 8
	}
	layout.RowsPerPage = rowsPerPage
	layout.PageCount = (len(layout.Parameters) + rowsPerPage - 1) / rowsPerPage
	if layout.PageCount < 1 {
		layout.PageCount = 1
	}
	if page < 0 {
		page = 0
	}
	if page >= layout.PageCount {
		page = layout.PageCount - 1
	}
	layout.Page = page
	start := page * rowsPerPage
	stop := start + rowsPerPage
	if stop > len(layout.Parameters) {
		stop = len(layout.Parameters)
	}
	if start < len(layout.Parameters) {
		layout.Visible = append([]engineRegistryParameter(nil), layout.Parameters[start:stop]...)
	}

	cardHeader := float32(43)
	cardH := cardHeader + rowH*float32(len(layout.Visible)) + 8
	cardRect := RectF{left, listTop, right, listTop + cardH}
	layout.Card = phase11SectionCard{Name: layout.SelectedName, Rect: cardRect}
	for j, p := range layout.Visible {
		rowTop := listTop + cardHeader + float32(j)*rowH
		row := RectF{left + 12, rowTop, right - 12, rowTop + rowH - 1}
		ctl := phase11ParamControl{Param: p, Row: row, Help: phase11ParamHelpRectSTB1(row)}
		if p.Type == "bool" {
			ctl.Reset = RectF{row.Right - 128, row.Top + 12, row.Right - 86, row.Top + 39}
			ctl.Toggle = RectF{row.Right - 74, row.Top + 12, row.Right - 14, row.Top + 39}
		} else {
			ctl.Reset = RectF{row.Right - 190, row.Top + 12, row.Right - 148, row.Top + 39}
			ctl.Minus = RectF{row.Right - 140, row.Top + 12, row.Right - 112, row.Top + 39}
			ctl.Value = RectF{row.Right - 106, row.Top + 9, row.Right - 48, row.Top + 42}
			ctl.Plus = RectF{row.Right - 42, row.Top + 12, row.Right - 14, row.Top + 39}
		}
		if fixedRegistryPolicy114(p.ApplyMode, p.Min, p.Max) {
			ctl.Reset, ctl.Minus, ctl.Plus, ctl.Toggle = RectF{}, RectF{}, RectF{}, RectF{}
			ctl.Value = RectF{row.Right - 140, row.Top + 9, row.Right - 14, row.Top + 42}
		}
		layout.Card.Controls = append(layout.Card.Controls, ctl)
	}
	pagerY := cardRect.Bottom + 9
	layout.Prev = RectF{right - 160, pagerY, right - 88, pagerY + 28}
	layout.Next = RectF{right - 78, pagerY, right, pagerY + 28}
	layout.Summary = RectF{left, pagerY, right - 170, pagerY + 28}
	return layout
}

func phase13CategoryCount(category string, params []engineRegistryParameter) int {
	count := 0
	for _, p := range params {
		if p.Category == category {
			count++
		}
	}
	return count
}

func phase13SearchScore(p engineRegistryParameter, query string) (int, bool) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return 0, false
	}
	label := strings.ToLower(parameterLabelAGP1(p.ID, p.Label))
	id := strings.ToLower(p.ID)
	section := strings.ToLower(p.Section)
	category := strings.ToLower(p.Category)
	desc := strings.ToLower(p.Description)
	if label == q || id == q {
		return 0, true
	}
	if strings.HasPrefix(label, q) || strings.HasPrefix(id, q) {
		return 1, true
	}
	if strings.Contains(label, q) {
		return 2, true
	}
	if strings.Contains(section, q) || strings.Contains(category, q) {
		return 3, true
	}
	if strings.Contains(id, q) {
		return 4, true
	}
	if strings.Contains(desc, q) {
		return 5, true
	}
	return 0, false
}

func phase13SearchResults(params []engineRegistryParameter, query string) []phase13SearchResult {
	out := make([]phase13SearchResult, 0)
	for _, p := range params {
		if score, ok := phase13SearchScore(p, query); ok {
			out = append(out, phase13SearchResult{Param: p, Score: score})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score < out[j].Score
		}
		if out[i].Param.Category != out[j].Param.Category {
			order := map[string]int{"人事": 0, "军事": 1, "外交": 2, "内政": 3}
			return order[out[i].Param.Category] < order[out[j].Param.Category]
		}
		if out[i].Param.Section != out[j].Param.Section {
			return phase12SectionPriority(out[i].Param.Category, out[i].Param.Section) < phase12SectionPriority(out[j].Param.Category, out[j].Param.Section)
		}
		return out[i].Param.Label < out[j].Param.Label
	})
	return out
}

func fixedRegistryPolicy114(applyMode string, min, max *int) bool {
	return applyMode == "fixed" && min != nil && max != nil && *min == *max
}

func phase11ParamHelpRectSTB1(row RectF) RectF {
	return RectF{row.Right - 245, row.Top + 8, row.Right - 209, row.Top + 33}
}

const ageToggleParameterAGP1 = "settings.personnel.age.disable"
const ageToggleLabelAGP1 = "武将能力随年龄变化"

// The Registry keeps its original disabled flag. Both views present a
// positive switch; clicks still flip the authoritative raw Registry value.
func parameterBoolViewAGP1(id string, value bool) bool {
	if id == ageToggleParameterAGP1 {
		return !value
	}
	return value
}

func parameterLabelAGP1(id, label string) string {
	if id == ageToggleParameterAGP1 {
		return ageToggleLabelAGP1
	}
	return label
}
