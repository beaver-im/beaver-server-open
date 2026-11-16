/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * beaver-server-header-v1
 */

package developer

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

)

// indexConfigTopK 从 index_config JSON 取检索条数，缺省返回 0（= 平台默认）。
func indexConfigTopK(raw string) int {
	m := parseJSONMap(raw)
	for _, key := range []string{"top_k", "topK"} {
		switch v := m[key].(type) {
		case float64:
			return int(v)
		case string:
			if n, err := strconv.Atoi(v); err == nil {
				return n
			}
		}
	}
	return 0
}

// mergeIndexConfig 把改动合并进原有 index_config。
// 覆盖式写入会把 embedding_endpoint / model 等凭据抹掉，所以只覆盖传入的键。
func mergeIndexConfig(existing, patch string) string {
	base := parseJSONMap(existing)
	overlay := parseJSONMap(patch)
	if len(overlay) == 0 {
		return existing
	}
	for k, v := range overlay {
		base[k] = v
	}
	merged, err := json.Marshal(base)
	if err != nil {
		return existing
	}
	return string(merged)
}

func parseJSONMap(raw string) map[string]interface{} {
	out := map[string]interface{}{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

// setIndexConfigTopK 在 index_config 上写 top_k（设置页只改检索条数时用）。
func setIndexConfigTopK(raw string, topK int) string {
	if topK <= 0 {
		return raw
	}
	return mergeIndexConfig(raw, `{"top_k":`+strconv.Itoa(topK)+`}`)
}

// parseRFC3339Unix 把 RPC 返回的时间字符串转成秒级时间戳，解析失败给 0。
func parseRFC3339Unix(raw string) int64 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05Z07:00", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.Unix()
		}
	}
	return 0
}
