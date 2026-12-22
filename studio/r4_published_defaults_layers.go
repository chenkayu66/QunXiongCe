// 群雄策 3.17 R4 · 选自 source/Engine/published_defaults_layers.go，仅保留离线声明。
package main

import "bytes"
import "encoding/json"
import "fmt"
import "sort"
import "strings"
import "strconv"
import "io"

type publishedDefaultsOverrides struct {
	Version       int                        `json:"version"`
	Initialized   bool                       `json:"initialized"`
	Values        map[string]json.RawMessage `json:"values"`
	LastLegacySHA string                     `json:"last_legacy_sha256,omitempty"`
	LastLegacy    map[string]json.RawMessage `json:"last_legacy,omitempty"`
	LastEffective map[string]json.RawMessage `json:"last_effective,omitempty"`
}

func defaultLayerDocument(raw []byte) (interface{}, error) {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var value interface{}
	if err := d.Decode(&value); err != nil {
		return nil, err
	}
	var trailing interface{}
	if err := d.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("参数JSON包含多余内容")
	}
	if _, ok := value.(map[string]interface{}); !ok {
		return nil, fmt.Errorf("参数必须是JSON对象")
	}
	return value, nil
}

func defaultLayerEscape(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1")
}

func defaultLayerUnescape(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~1", "/"), "~0", "~")
}

func defaultLayerLeaves(value interface{}) map[string]json.RawMessage {
	out := make(map[string]json.RawMessage)
	var walk func(interface{}, string)
	walk = func(v interface{}, path string) {
		switch node := v.(type) {
		case map[string]interface{}:
			for key, child := range node {

				if key != "version" {
					walk(child, path+"/"+defaultLayerEscape(key))
				}
			}
		case []interface{}:
			for i, child := range node {
				walk(child, path+"/"+strconv.Itoa(i))
			}
		default:
			if path != "" {
				out[path], _ = json.Marshal(v)
			}
		}
	}
	walk(value, "")
	return out
}

func defaultLayerCopyValues(source map[string]json.RawMessage) map[string]json.RawMessage {
	out := make(map[string]json.RawMessage, len(source))
	for k, v := range source {
		out[k] = append(json.RawMessage(nil), v...)
	}
	return out
}

func defaultLayerCopyState(s publishedDefaultsOverrides) publishedDefaultsOverrides {
	s.Values = defaultLayerCopyValues(s.Values)
	s.LastLegacy = defaultLayerCopyValues(s.LastLegacy)
	s.LastEffective = defaultLayerCopyValues(s.LastEffective)
	return s
}

func defaultLayerReconcileLegacy(s publishedDefaultsOverrides, baseline, author, legacy, present map[string]json.RawMessage, digest string, exists bool) publishedDefaultsOverrides {
	s = defaultLayerCopyState(s)
	if s.Values == nil {
		s.Values = make(map[string]json.RawMessage)
	}
	current := make(map[string]json.RawMessage)
	for path := range present {
		if v, ok := legacy[path]; ok {
			current[path] = v
		}
	}
	if !s.Initialized {
		if exists {
			for path, value := range current {
				if old, known := baseline[path]; !known || !bytes.Equal(value, old) || defaultLayerDerivedSourceChanged(present[path], legacy, baseline) {
					s.Values[path] = append(json.RawMessage(nil), value...)
				}
			}
		}
		s.Initialized = true
	} else if exists && digest != s.LastLegacySHA {
		previous := s.LastLegacy
		if s.LastLegacySHA == "" {
			previous = s.LastEffective
		}
		for path, value := range current {
			if !bytes.Equal(value, previous[path]) || defaultLayerDerivedSourceChanged(present[path], legacy, previous) {
				s.Values[path] = append(json.RawMessage(nil), value...)
			}
		}

		if s.LastLegacySHA != "" {
			for path := range s.LastLegacy {
				if _, ok := current[path]; !ok {
					delete(s.Values, path)
				}
			}
		}
	}
	if exists {
		s.LastLegacySHA = digest
		s.LastLegacy = current
	} else {
		s.LastLegacySHA = ""
		s.LastLegacy = nil
	}
	s.Version = 1
	return s
}

func defaultLayerSetLeaf(document interface{}, pointer string, raw json.RawMessage) (bool, error) {
	if !strings.HasPrefix(pointer, "/") {
		return false, fmt.Errorf("覆盖参数路径无效：%s", pointer)
	}
	parts := strings.Split(pointer[1:], "/")
	var value interface{}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := d.Decode(&value); err != nil {
		return false, err
	}
	var trailing interface{}
	if err := d.Decode(&trailing); err != io.EOF {
		return false, fmt.Errorf("覆盖参数JSON包含多余内容")
	}
	if _, ok := value.(map[string]interface{}); ok {
		return false, fmt.Errorf("覆盖参数必须为叶值")
	}
	if _, ok := value.([]interface{}); ok {
		return false, fmt.Errorf("覆盖参数必须为叶值")
	}
	cur := document
	for i, part := range parts {
		part = defaultLayerUnescape(part)
		last := i == len(parts)-1
		switch node := cur.(type) {
		case map[string]interface{}:
			child, ok := node[part]
			if !ok {
				return false, nil
			}
			if part == "version" {
				return false, fmt.Errorf("不能覆盖参数架构版本")
			}
			if last {
				if _, container := child.(map[string]interface{}); container {
					return false, fmt.Errorf("覆盖参数路径必须指向叶值")
				}
				if _, container := child.([]interface{}); container {
					return false, fmt.Errorf("覆盖参数路径必须指向叶值")
				}
				node[part] = value
				return true, nil
			}
			cur = child
		case []interface{}:
			index, err := strconv.Atoi(part)
			if err != nil || index < 0 || index >= len(node) {
				return false, nil
			}
			if last {
				if _, container := node[index].(map[string]interface{}); container {
					return false, fmt.Errorf("覆盖参数路径必须指向叶值")
				}
				if _, container := node[index].([]interface{}); container {
					return false, fmt.Errorf("覆盖参数路径必须指向叶值")
				}
				node[index] = value
				return true, nil
			}
			cur = node[index]
		default:
			return false, nil
		}
	}
	return false, nil
}

func defaultLayerMerge(author []byte, s publishedDefaultsOverrides) ([]byte, error) {
	doc, err := defaultLayerDocument(author)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(s.Values))
	for k := range s.Values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, path := range keys {

		if _, err = defaultLayerSetLeaf(doc, path, s.Values[path]); err != nil {
			return nil, err
		}
	}
	return json.Marshal(doc)
}

func defaultLayerRecordChanges(s publishedDefaultsOverrides, before, after map[string]json.RawMessage) publishedDefaultsOverrides {
	s = defaultLayerCopyState(s)
	for path, value := range after {
		if !bytes.Equal(value, before[path]) {
			s.Values[path] = append(json.RawMessage(nil), value...)
		}
	}
	return s
}

func defaultLayerDerivedSourceChanged(marker json.RawMessage, current, previous map[string]json.RawMessage) bool {
	if len(marker) == 0 || marker[0] != '{' {
		return false
	}
	var provenance struct {
		Sources            []string `json:"derived_sources"`
		LegacySourceCustom bool     `json:"legacy_source_custom"`
		SuppressSourceDiff bool     `json:"suppress_source_diff"`
	}
	if json.Unmarshal(marker, &provenance) != nil {
		return false
	}
	if provenance.LegacySourceCustom {
		return true
	}
	if provenance.SuppressSourceDiff {
		return false
	}
	for _, source := range provenance.Sources {
		if value, ok := current[source]; ok && !bytes.Equal(value, previous[source]) {
			return true
		}
	}
	return false
}
