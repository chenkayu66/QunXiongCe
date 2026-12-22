package main

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

//go:embed effects.json
var effects []byte

type effect struct {
	Min, Max               int
	Name, Group, Unit, Tip string
}

var section = regexp.MustCompile("(?i)^\\[Personality\\.([0-9]+)\\]$")
var slot = regexp.MustCompile("(?i)^(effect|value|condition)([1-4])$")

func traitText(b []byte) (string, bool, error) {
	if bytes.HasPrefix(b, []byte{255, 254}) && len(b)%2 == 0 {
		arr := make([]uint16, (len(b)-2)/2)
		for i := range arr {
			arr[i] = binary.LittleEndian.Uint16(b[2+i*2:])
		}
		s := string(utf16.Decode(arr))
		if bytes.Equal(encodeINI(s, true), b) {
			return s, true, nil
		}
	} else if utf8.Valid(b) {
		return string(b), false, nil
	}
	return "", false, errors.New("个性表需要 UTF-16LE（带 BOM）或 UTF-8")
}
func encodeINI(s string, wide bool) []byte {
	if !wide {
		return []byte(s)
	}
	b := []byte{255, 254}
	for _, u := range utf16.Encode([]rune(s)) {
		b = binary.LittleEndian.AppendUint16(b, u)
	}
	return b
}

// Edit values of existing effects only. Preserve binding, conditions and unknown keys.
func traits(b []byte, change edits) ([]parameterRegistryItem, []byte, error) {
	s, wide, err := traitText(b)
	if err != nil {
		return nil, nil, err
	}
	var catalog map[string]effect
	if err = json.Unmarshal(effects, &catalog); err != nil {
		return nil, nil, err
	}
	lines := strings.Split(s, "\n")
	groups := map[string]map[string]int{}
	var order []string
	id := ""
	schema := false
	for i, l := range lines {
		t := strings.TrimSpace(strings.TrimPrefix(l, "\ufeff"))
		if strings.HasPrefix(t, "[") {
			id = ""
			if strings.EqualFold(t, "[CKY]") {
				id = "CKY"
			} else if m := section.FindStringSubmatch(t); m != nil {
				id = m[1]
				order = append(order, id)
			}
			if id != "" {
				if groups[id] != nil {
					return nil, nil, errors.New("个性分组重复")
				}
				groups[id] = map[string]int{}
			}
			continue
		}
		if id == "" {
			continue
		}
		k, v, ok := strings.Cut(t, "=")
		if !ok {
			continue
		}
		k = strings.ToLower(strings.TrimSpace(k))
		if id == "CKY" && k == "schemaversion" {
			schema = strings.TrimSpace(v) == "1"
		}
		if k != "name" && !slot.MatchString(k) {
			continue
		}
		if _, ok := groups[id][k]; ok {
			return nil, nil, errors.New("个性键重复")
		}
		groups[id][k] = i
	}
	if !schema || len(order) == 0 {
		return nil, nil, errors.New("需要第 1 版 CKY 个性表")
	}
	var all []parameterRegistryItem
	applied := 0
	for _, key := range order {
		g := groups[key]
		get := func(k string) string {
			if i, ok := g[k]; ok {
				_, v, _ := strings.Cut(lines[i], "=")
				return strings.TrimSpace(v)
			}
			return ""
		}
		for _, n := range []string{"1", "2", "3", "4"} {
			code := get("effect" + n)
			if code == "" || code == "0" {
				continue
			}
			a, ok := catalog[code]
			if !ok {
				continue
			}
			k := "value" + n
			val, e := strconv.Atoi(get(k))
			if e != nil {
				return nil, nil, fmt.Errorf("个性 %s 的数值错误", key)
			}
			d := parameterRegistryDefinition{ID: "trait." + key + "." + n, Category: "个性", Section: a.Group, Label: get("name") + " · " + a.Name, Type: "int", Default: val, Min: &a.Min, Max: &a.Max, Unit: a.Unit, Description: "槽 " + n + " · 效果 " + code + "　" + a.Tip}
			all = append(all, parameterRegistryItem{parameterRegistryDefinition: d, Current: val})
			if raw, ok := change[d.ID]; ok {
				if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
					return nil, nil, errors.New("数值不可为空")
				}
				x, err := parameterRegistryDecodeValue(d, raw)
				if err != nil {
					return nil, nil, err
				}
				i := g[k]
				line := lines[i]
				idx := strings.Index(line, "=") + 1
				lines[i] = line[:idx] + strings.Replace(line[idx:], get(k), strconv.Itoa(x.(int)), 1)
				applied++
			}
		}
	}
	if len(all) == 0 || applied != len(change) {
		return nil, nil, errors.New("未找到对应的可调整效果")
	}
	return all, encodeINI(strings.Join(lines, "\n"), wide), nil
}
