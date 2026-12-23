package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

//go:embed overlay_fields.json
var overlayFields []byte

//go:embed overlay_defaults.json
var overlayDefaults []byte

type displayField struct {
	Key, Title, Section, Unit, Tip string
	Min, Max, Scale                int
	Bool                           bool
}

// 只从白名单取字段，绝不在文件中添加缺失的分支。
func displaySlot(root any, path string) (any, func(any), bool) {
	cur := root
	var set func(any)
	for _, k := range strings.Split(path, ".") {
		switch obj := cur.(type) {
		case map[string]any:
			v, ok := obj[k]
			if !ok {
				return nil, nil, false
			}
			cur = v
			set = func(val any) { obj[k] = val }
		case []any:
			i, e := strconv.Atoi(k)
			if e != nil || i < 0 || i >= len(obj) {
				return nil, nil, false
			}
			cur = obj[i]
			set = func(val any) { obj[i] = val }
		default:
			return nil, nil, false
		}
	}
	return cur, set, true
}
func displayValue(f displayField, raw any) (any, bool) {
	if f.Bool {
		v, ok := raw.(bool)
		return v, ok
	}
	n, ok := raw.(json.Number)
	if !ok {
		return nil, false
	}
	v, e := n.Float64()
	scaled := v * float64(f.Scale)
	if e != nil || scaled < float64(f.Min) || scaled > float64(f.Max) || math.Abs(scaled-math.Round(scaled)) > 1e-7 {
		return nil, false
	}
	return int(math.Round(scaled)), true
}
func displayTree(data []byte) any {
	var out any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if dec.Decode(&out) != nil {
		return nil
	}
	return out
}
func checkWeather(tree any) error {
	v, _, ok := displaySlot(tree, "weather.rules")
	if !ok {
		return errors.New("方案没有天气规则")
	}
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	type rawRules weatherRulesW1
	var orig rawRules
	if json.Unmarshal(b, &orig) != nil || orig.Version != 3 {
		return errors.New("需要版本 3 的天气规则")
	}
	normal := weatherRulesW1(orig)
	normal.sanitize()
	if normal != weatherRulesW1(orig) {
		return errors.New("请检查天气时长和概率。雾、夜、雨合计不能超过 100%，冬季普通雪和大雪合计不能超过 100%")
	}
	return nil
}
func displayItems(data []byte, changes edits) ([]parameterRegistryItem, []byte, error) {
	var fields []displayField
	if e := json.Unmarshal(overlayFields, &fields); e != nil {
		return nil, nil, e
	}
	tree, base := displayTree(data), displayTree(overlayDefaults)
	list := []parameterRegistryItem{}
	applied := 0
	weatherChanged := false
	for _, f := range fields {
		current, set, ok := displaySlot(tree, f.Key)
		if !ok {
			continue
		}
		v, ok := displayValue(f, current)
		if !ok {
			continue
		}
		raw, _, _ := displaySlot(base, f.Key)
		initial, _ := displayValue(f, raw)
		id := "overlay." + f.Key
		d := parameterRegistryDefinition{ID: id, Label: f.Title, Category: "界面", Section: f.Section, Type: "int", Unit: f.Unit, Default: initial, Description: f.Tip, ApplyMode: "save", Owner: "overlay", SourceVersion: "R4"}
		if strings.HasPrefix(f.Key, "weather.") {
			d.Category = "天气"
		}
		if f.Bool {
			d.Type = "bool"
		} else {
			d.Min = registryIntPtr(f.Min)
			d.Max = registryIntPtr(f.Max)
		}
		if delta, present := changes[id]; present {
			if f.Bool {
				if string(delta) != "true" && string(delta) != "false" {
					return nil, nil, fmt.Errorf("%s 需要开关值", f.Title)
				}
				v = string(delta) == "true"
				set(v)
			} else {
				n, e := strconv.Atoi(string(delta))
				if e != nil || n < f.Min || n > f.Max {
					return nil, nil, fmt.Errorf("%s 需要 %d 至 %d 之间的整数", f.Title, f.Min, f.Max)
				}
				v = n
				if f.Scale == 1 {
					set(n)
				} else {
					set(float64(n) / float64(f.Scale))
				}
			}
			applied++
			weatherChanged = weatherChanged || strings.HasPrefix(f.Key, "weather.rules.")
		}
		list = append(list, parameterRegistryItem{parameterRegistryDefinition: d, Current: v})
	}
	if applied != len(changes) {
		return nil, nil, errors.New("界面或天气选项不在原方案中，或版本不受支持")
	}
	if applied == 0 {
		return list, data, nil
	}
	if weatherChanged {
		if e := checkWeather(tree); e != nil {
			return nil, nil, e
		}
	}
	// 未修改界面项时整个文件保持原字节。修改时保留未知键与数值精度。
	out, e := json.Marshal(tree)
	if len(out) > 2<<20 {
		return nil, nil, errors.New("界面文件超出限制")
	}
	return list, out, e
}
