package main

import (
	"errors"
	"strings"
)

type viewOptions struct {
	Height int
	Query  string
}
type panelGroup struct {
	Category, Subtitle, Section string
	Pages                       [][]string
}
type panelHint struct {
	Label   string
	Reverse bool
	Choices map[int]string
	Step    int
	Apply   string
}
type panelView struct {
	Items  []parameterRegistryItem
	Groups []panelGroup
	Hints  map[string]panelHint
}

// 使用原面板的分栏、分页和搜索。浏览器只按 ID 绘制控件，不继承游戏窗口依赖。
func panel(list []parameterRegistryItem, v viewOptions) panelView {
	out := panelView{Items: list, Hints: make(map[string]panelHint)}
	for _, p := range list {
		h := panelHint{Label: parameterLabelAGP1(p.ID, p.Label), Reverse: parameterBoolViewAGP1(p.ID, false), Apply: phase11ApplyLabel(p), Step: phase11ParameterStep(p)}
		if p.Min != nil && p.Max != nil && *p.Max-*p.Min < 20 {
			for i := *p.Min; i <= *p.Max; i++ {
				if text, ok := phase12ChoiceText(p, i); ok {
					if h.Choices == nil {
						h.Choices = map[int]string{}
					}
					h.Choices[i] = text
				}
			}
		}
		out.Hints[p.ID] = h
	}
	height := float32(max(640, min(v.Height, 1200)))
	for _, cat := range []string{"人事", "军事", "外交", "内政", "界面", "天气"} {
		if phase13CategoryCount(cat, list) == 0 {
			continue
		}
		for i, name := range phase12CategorySections(cat, list) {
			g := panelGroup{Category: cat, Subtitle: phase11CategorySubtitle(cat), Section: name}
			if cat == "界面" {
				g.Subtitle = "调整面板缩放、地图和战斗提示。百分比写回时会转换为原方案的单位。"
			}
			if cat == "天气" {
				g.Subtitle = "设置天气时长、冬季降雪、环境音和火攻。天气规则按原版第 3 版校验。"
			}
			for page := 0; ; page++ {
				l := phase12BuildCategoryLayout(1380, height, cat, list, i, page)
				ids := []string{}
				for _, p := range l.Visible {
					ids = append(ids, p.ID)
				}
				g.Pages = append(g.Pages, ids)
				if page+1 >= l.PageCount {
					break
				}
			}
			out.Groups = append(out.Groups, g)
		}
	}
	return out
}
func searchPanel(list []parameterRegistryItem, query string) ([]string, error) {
	if len(query) > 512 {
		return nil, errors.New("搜索词过长")
	}
	var alias []string
	for _, p := range list {
		if p.ID == ageToggleParameterAGP1 && strings.Contains(p.Label, query) {
			alias = append(alias, p.ID)
		}
	}
	results := phase13SearchResults(list, query)
	ids := []string{}
	for _, r := range results {
		ids = append(ids, r.Param.ID)
		if r.Param.ID == ageToggleParameterAGP1 {
			alias = nil
		}
	}
	return append(ids, alias...), nil
}
