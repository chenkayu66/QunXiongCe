package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"time"
)

//go:embed defaults.json
var baseline []byte

type edits map[string]json.RawMessage
type bundleInfo struct {
	Format   string `json:"format"`
	Version  int    `json:"version"`
	Created  string `json:"created_at"`
	Scenario *bool  `json:"has_scenario"`
	Auto     *bool  `json:"auto_apply_scenario"`
}

func unpack(data []byte) ([]byte, []byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(zr.File) < 2 || len(zr.File) > 3 {
		return nil, nil, errors.New("仅接受包含清单和参数的 .ckyai 方案")
	}
	seen := map[string][]byte{}
	for _, f := range zr.File {
		if (f.Name != "settings.json" && f.Name != "manifest.json" && f.Name != "overlay.json") || seen[f.Name] != nil || f.UncompressedSize64 > 2<<20 {
			return nil, nil, errors.New("方案含重复、额外或过大的条目")
		}
		r, e := f.Open()
		if e != nil {
			return nil, nil, e
		}
		b, e := io.ReadAll(io.LimitReader(r, (2<<20)+1))
		r.Close()
		if e != nil || len(b) > 2<<20 || !json.Valid(b) {
			return nil, nil, errors.New("压缩内容损坏或不是有效 JSON")
		}
		seen[f.Name] = b
	}
	var m bundleInfo
	if json.Unmarshal(seen["manifest.json"], &m) != nil || m.Format != "CKYAI_BUNDLE" || m.Version != 1 || m.Scenario == nil || m.Auto == nil || *m.Scenario || *m.Auto {
		return nil, nil, errors.New("不接受剧本部署包或未知清单")
	}
	b := seen["settings.json"]
	_, err = decode(b)
	return b, seen["overlay.json"], err
}
func pack(settings, overlay []byte) ([]byte, error) {
	if _, e := decode(settings); e != nil {
		return nil, e
	}
	no := false
	man, _ := json.Marshal(bundleInfo{"CKYAI_BUNDLE", 1, time.Now().Format(time.RFC3339), &no, &no})
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, v := range []struct {
		name string
		data []byte
	}{{"manifest.json", man}, {"settings.json", settings}, {"overlay.json", overlay}} {
		if v.data == nil {
			continue
		}
		w, err := zw.Create(v.name)
		if err != nil {
			return nil, err
		}
		if _, err = w.Write(v.data); err != nil {
			return nil, err
		}
	}
	if e := zw.Close(); e != nil {
		return nil, e
	}
	check, front, e := unpack(buf.Bytes())
	if e != nil || !bytes.Equal(check, settings) || !bytes.Equal(front, overlay) {
		return nil, errors.New("方案回读校验失败")
	}
	return buf.Bytes(), nil
}
func decode(b []byte) (savedDefaults, error) {
	var d savedDefaults
	if err := json.Unmarshal(b, &d); err != nil {
		return d, err
	}
	if d.Version != savedDefaultsCurrentVersion || d.PoliticalRules.Version != politicalRuleConfigVersion {
		return d, errors.New("需要 3.17 的版本 62 参数和版本 20 政治规则")
	}
	// Reject partial or truncated profiles before decoding missing keys as zero.
	doc, e := defaultLayerDocument(b)
	if e != nil {
		return d, e
	}
	base, e := defaultLayerDocument(baseline)
	if e != nil {
		return d, e
	}
	if e = shape(base, doc, ""); e != nil {
		return d, e
	}
	if e = validateSavedDefaults(d); e != nil {
		return d, e
	}
	return d, d.AbilityGrowth.validate()
}
func shape(base, doc any, path string) error {
	fail := func() error { return fmt.Errorf("缺少参数或类型、长度不符 %s", path) }
	switch v := base.(type) {
	case map[string]any:
		x, ok := doc.(map[string]any)
		if !ok {
			return fail()
		}
		for k, sub := range v {
			if e := shape(sub, x[k], path+"/"+k); e != nil {
				return e
			}
		}
	case []any:
		x, ok := doc.([]any)
		if !ok || len(x) != len(v) {
			return fail()
		}
		for i, sub := range v {
			if e := shape(sub, x[i], fmt.Sprintf("%s/%d", path, i)); e != nil {
				return e
			}
		}
	case bool:
		if _, ok := doc.(bool); !ok {
			return fail()
		}
	case json.Number:
		if _, ok := doc.(json.Number); !ok {
			return fail()
		}
	}
	return nil
}

// Exclude single-value ranges and the original transient "check now" action.
func readOnly(def parameterRegistryDefinition) bool {
	return def.ApplyMode == "fixed" || def.ID == "settings.ruler_children.check_now" || (def.Type == "int" && def.Min != nil && def.Max != nil && *def.Min == *def.Max)
}
func items(b []byte) ([]parameterRegistryItem, error) {
	d, e := decode(b)
	if e != nil {
		return nil, e
	}
	all, e := parameterRegistryList(d)
	if e != nil {
		return nil, e
	}
	base, e := decode(baseline)
	if e != nil {
		return nil, e
	}
	for i := range all {
		x := &all[i]
		if readOnly(x.parameterRegistryDefinition) {
			x.ApplyMode = "fixed"
		}
		x.Default, e = registryValueForR2(base, x.parameterRegistryDefinition)
		if e != nil {
			return nil, e
		}
	}
	return all, nil
}
func values(d savedDefaults) (map[string]json.RawMessage, error) {
	b, e := json.Marshal(d)
	if e != nil {
		return nil, e
	}
	v, e := defaultLayerDocument(b)
	if e != nil {
		return nil, e
	}
	return defaultLayerLeaves(v), nil
}

// Apply all changed fields together so related thresholds can move in one step.
// Merge only changed leaves into the imported document, retaining unknown fields.
func apply(b []byte, changes edits) ([]byte, error) {
	d, e := decode(b)
	if e != nil {
		return nil, e
	}
	if len(changes) == 0 {
		return b, nil
	}
	before, e := values(d)
	if e != nil {
		return nil, e
	}
	_, idx := registryMetadataR2()
	defs := parameterRegistryPhase1Definitions()
	ids := make([]string, 0, len(changes))
	for id := range changes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		i, ok := idx[id]
		if !ok {
			return nil, fmt.Errorf("未登记参数 %s", id)
		}
		def := defs[i]
		raw := changes[id]
		if readOnly(def) || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return nil, fmt.Errorf("%s 固定或输入为空", def.Label)
		}
		val, err := parameterRegistryDecodeValue(def, raw)
		if err != nil {
			return nil, err
		}
		switch def.Owner {
		case "savedDefaults":
			err = parameterRegistrySetSavedField(&d, def.SavedField, val)
		case "PoliticalRuleConfig":
			n, valid := val.(int)
			if !valid {
				return nil, errors.New("政治参数必须为整数")
			}
			err = politicalRuleSetValue(&d.PoliticalRules, id, n)
			if id == "global.independence_rate_pct" {
				d.RebellionRiskPct = n
			}
		default:
			return nil, fmt.Errorf("未知参数来源 %s", id)
		}
		if err != nil {
			return nil, err
		}
	}
	if e = validateSavedDefaults(d); e != nil {
		return nil, e
	}
	after, e := values(d)
	if e != nil {
		return nil, e
	}
	diff := defaultLayerRecordChanges(publishedDefaultsOverrides{Values: edits{}}, before, after)
	result, e := defaultLayerMerge(b, diff)
	if e != nil {
		return nil, e
	}
	verify, e := decode(result)
	if e != nil {
		return nil, e
	}
	for _, id := range ids {
		v, err := registryValueForR2(verify, defs[idx[id]])
		if err != nil {
			return nil, err
		}
		raw, _ := json.Marshal(v)
		if !bytes.Equal(raw, bytes.TrimSpace(changes[id])) {
			return nil, fmt.Errorf("回读时参数不一致 %s", id)
		}
	}
	return result, nil
}
