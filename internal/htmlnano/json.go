package htmlnano

import (
	"cmp"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"
)

// JSON.parse keeps the last value at a duplicate key's original position.
// JSON.stringify enumerates array-index keys first and uses binary64 numbers.
type jsonMember struct {
	key   string
	index uint64
	value any
}

func readJSON(d *json.Decoder) any {
	t, _ := d.Token()
	switch t {
	case json.Delim('{'):
		var members []jsonMember
		seen := map[string]int{}
		for d.More() {
			k, _ := d.Token()
			key := k.(string)
			v := readJSON(d)
			if i, ok := seen[key]; ok {
				members[i].value = v
				continue
			}
			seen[key] = len(members)
			index, err := strconv.ParseUint(key, 10, 32)
			if err != nil || strconv.FormatUint(index, 10) != key {
				index = math.MaxUint32
			}
			members = append(members, jsonMember{key, index, v})
		}
		d.Token()
		slices.SortStableFunc(members, func(a, b jsonMember) int { return cmp.Compare(a.index, b.index) })
		return members
	case json.Delim('['):
		var values []any
		for d.More() {
			values = append(values, readJSON(d))
		}
		d.Token()
		return values
	}
	return t
}

func writeJSON(b *strings.Builder, v any) {
	switch t := v.(type) {
	case []jsonMember:
		b.WriteByte('{')
		for i, m := range t {
			if i != 0 {
				b.WriteByte(',')
			}
			writeJSON(b, m.key)
			b.WriteByte(':')
			writeJSON(b, m.value)
		}
		b.WriteByte('}')
	case []any:
		b.WriteByte('[')
		for i, x := range t {
			if i != 0 {
				b.WriteByte(',')
			}
			writeJSON(b, x)
		}
		b.WriteByte(']')
	case string:
		b.WriteByte('"')
		for _, c := range t {
			if c < 32 || c == '"' || c == '\\' {
				q, _ := json.Marshal(string(c))
				b.Write(q[1 : len(q)-1])
			} else {
				b.WriteRune(c)
			}
		}
		b.WriteByte('"')
	case json.Number:
		f, _ := t.Float64()
		if f == 0 {
			b.WriteByte('0')
		} else if math.IsInf(f, 0) {
			b.WriteString("null")
		} else {
			q, _ := json.Marshal(f)
			b.Write(q)
		}
	default:
		q, _ := json.Marshal(t)
		b.Write(q)
	}
}
func minifyJSON(src string) string {
	if !json.Valid([]byte(src)) {
		return ""
	}
	d := json.NewDecoder(strings.NewReader(src))
	d.UseNumber()
	var b strings.Builder
	writeJSON(&b, readJSON(d))
	return b.String()
}
