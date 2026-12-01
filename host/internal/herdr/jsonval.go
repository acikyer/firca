package herdr

import (
	"encoding/json"
	"strings"

	"github.com/acikyer/firca/host/internal/jstext"
)

type object = map[string]any

func parseObject(raw string) object {
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil
	}
	m, _ := v.(object)
	return m
}

func asObject(v any) object {
	m, _ := v.(object)
	return m
}

func asList(v any) []any {
	l, _ := v.([]any)
	return l
}

func strOf(m object, key string) (string, bool) {
	s, ok := m[key].(string)
	return s, ok
}

func optStr(m object, key string) *string {
	if s, ok := strOf(m, key); ok {
		return &s
	}
	return nil
}

func optInt(m object, key string) *int {
	f, ok := m[key].(float64)
	if !ok {
		return nil
	}
	n := int(f)
	return &n
}

func mentions(out Output, word string) bool {
	return strings.Contains(jstext.Lower(out.Stderr+"\n"+out.Stdout), word)
}
