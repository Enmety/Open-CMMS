package store

import (
	"database/sql"
	"encoding/json"
	"time"
)

func now() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func timeAddHours(hours int) string {
	return time.Now().UTC().Add(time.Duration(hours) * time.Hour).Format(time.RFC3339)
}

func today() string {
	return time.Now().UTC().Format("2006-01-02")
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func asBool(v int) bool { return v != 0 }

func nullInt(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}

func scanNullInt(n sql.NullInt64) *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}

func scanNullString(n sql.NullString) string {
	if !n.Valid {
		return ""
	}
	return n.String
}

func jsonMap(raw string) map[string]any {
	out := map[string]any{}
	if raw == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	if out == nil {
		return map[string]any{}
	}
	return out
}

func jsonAny(raw string) any {
	if raw == "" {
		return nil
	}
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil
	}
	return v
}

func jsonList(raw string) []string {
	var out []string
	if raw == "" {
		return []string{}
	}
	_ = json.Unmarshal([]byte(raw), &out)
	if out == nil {
		return []string{}
	}
	return out
}

func mustJSON(v any) string {
	if v == nil {
		return "{}"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func mustJSONList(v []string) string {
	if v == nil {
		return "[]"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "[]"
	}
	return string(b)
}
