package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// CSV 仅描述 4.65-AUD28 的用户可见列。键为不含换行的 UTF-8 表头摘要。
// null 表示实验或保留列。导出时仍为它留出空位，旧编辑器按列号读取。
//
//go:embed scenario.json
var scenarioCatalog []byte

type column struct {
	Name     string
	Min, Max int
}
type sheetSpec struct {
	Title  string
	Count  int
	Fields []*column
}
type sheet struct {
	Title  string
	Fields []column
	Rows   [][]string
}

func openSheet(data []byte, delta edits) (sheet, []byte, error) {
	var table sheet
	fail := func(msg string) (sheet, []byte, error) { return sheet{}, nil, errors.New(msg) }
	if len(data) > 2<<20 {
		return fail("剧本表不能超过 2 MiB")
	}
	s, wide, e := traitText(data)
	if e != nil || !wide || strings.ContainsRune(s, 0) {
		return fail("请选择 4.65-AUD28 编辑器导出的 UTF-16LE CSV 原表，需有 BOM")
	}
	s = strings.TrimSuffix(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	if strings.ContainsRune(s, '\r') || strings.Count(s, "\n") > 2000 {
		return fail("记录数或换行格式异常")
	}
	header, body, ok := strings.Cut(s, "\n")
	if !ok || len(header) > 8192 || !strings.HasPrefix(header, "编号,名称,") {
		return fail("缺少编号、名称或原始表头")
	}
	var catalog map[string]sheetSpec
	if json.Unmarshal(scenarioCatalog, &catalog) != nil {
		return fail("列定义文件损坏")
	}
	spec, known := catalog[fmt.Sprintf("%x", sha256.Sum256([]byte(header)))]
	if !known {
		return fail("无法识别此页或列顺序已变。请从原编辑器重新导出受支持的表")
	}
	labels := strings.Split(header, ",")
	if len(labels) != 2+len(spec.Fields) || strings.Count(body, "\n")+1 != spec.Count {
		return fail("请打开完整原表，不能将增量表当作原表")
	}
	table.Title = spec.Title
	index := make(map[string]int)
	for j, field := range spec.Fields {
		if field == nil {
			continue
		}
		if field.Name != labels[2+j] || index[field.Name] != 0 || field.Min > field.Max {
			return fail("列定义与原表不匹配")
		}
		index[field.Name] = 2 + j
		table.Fields = append(table.Fields, *field)
	}
	for i, line := range strings.Split(body, "\n") {
		if strings.Count(line, ",") != len(labels)-1 {
			return fail(fmt.Sprintf("第 %d 行列数不符。请使用原始导出表", i+2))
		}
		row := strings.Split(line, ",")
		if row[0] != strconv.Itoa(i+1) {
			return fail(fmt.Sprintf("第 %d 行编号异常。请保留原始顺序", i+2))
		}
		out := []string{row[0], row[1]}
		for j, field := range spec.Fields {
			value := row[j+2]
			n, err := strconv.ParseInt(value, 10, 32)
			if err != nil || strconv.FormatInt(n, 10) != value {
				return fail(fmt.Sprintf("第 %d 行第 %d 列应是原始整数", i+2, j+3))
			}
			// 个别未使用的记录带有哨兵值。原值可看，不自动修正。
			if field != nil {
				out = append(out, value)
			}
		}
		table.Rows = append(table.Rows, out)
	}
	pending := make(map[int][]string)
	keys := make([]string, 0, len(delta))
	for key := range delta {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		id, label, _ := strings.Cut(key, ".")
		row, err := strconv.Atoi(id)
		idx, valid := index[label]
		if err != nil || row < 1 || row > spec.Count || strconv.Itoa(row) != id || !valid {
			return fail("未知编号或不可写列 " + key)
		}
		value, err := strconv.ParseInt(string(delta[key]), 10, 32)
		f := spec.Fields[idx-2]
		if err != nil || value < int64(f.Min) || value > int64(f.Max) {
			return fail(fmt.Sprintf("%s 需要 %d 到 %d 之间的整数", key, f.Min, f.Max))
		}
		pos := 2
		for n := 0; n < idx-2; n++ {
			if spec.Fields[n] != nil {
				pos++
			}
		}
		next := strconv.Itoa(int(value))
		if table.Rows[row-1][pos] == next {
			continue
		}
		table.Rows[row-1][pos] = next
		if pending[row] == nil {
			pending[row] = make([]string, len(labels))
			pending[row][0] = id
		}
		pending[row][idx] = next
	}
	if len(pending) == 0 {
		return table, nil, nil
	}
	var patch strings.Builder
	patch.WriteString(header + "\r\n")
	for i := 1; i <= spec.Count; i++ {
		if row := pending[i]; row != nil {
			patch.WriteString(strings.Join(row, ",") + "\r\n")
		}
	}
	return table, encodeINI(patch.String(), true), nil
}
func scenarioRequest(x request) (any, []byte, error) {
	table, patch, err := openSheet(x.File, x.Changes)
	if err != nil {
		return nil, nil, err
	}
	switch x.Operation {
	case "open":
		return table, nil, nil
	case "export":
		if patch == nil {
			return nil, nil, errors.New("没有实际改动，请先调整数值")
		}
		return nil, patch, nil
	}
	return nil, nil, errors.New("此操作不适用于剧本表")
}
