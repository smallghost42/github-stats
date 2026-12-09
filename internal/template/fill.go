package template

import (
	"fmt"
	"strconv"
	"strings"
)

// Value is either an integer rendered with comma separators or a literal
// string.
type Value struct {
	Int   uint64
	Str   string
	IsInt bool
}

func Int(n uint64) Value { return Value{Int: n, IsInt: true} }

func Str(s string) Value { return Value{Str: s} }

// Fill replaces every "{{ name }}" placeholder with the matching value.
// A placeholder without a closing "}}" is kept as literal text. An unknown
// field is an error.
func Fill(tmpl string, values map[string]Value) (string, error) {
	var b strings.Builder
	b.Grow(len(tmpl))
	i := 0
	for i < len(tmpl) {
		startRel := strings.Index(tmpl[i:], "{{")
		if startRel < 0 {
			b.WriteString(tmpl[i:])
			break
		}
		start := i + startRel
		b.WriteString(tmpl[i:start])

		endRel := strings.Index(tmpl[start+2:], "}}")
		if endRel < 0 {
			b.WriteString(tmpl[start:])
			break
		}
		end := start + 2 + endRel
		name := strings.Trim(tmpl[start+2:end], " ")
		value, ok := values[name]
		if !ok {
			return "", fmt.Errorf("invalid field %q", name)
		}
		if value.IsInt {
			b.WriteString(thousands(value.Int))
		} else {
			b.WriteString(value.Str)
		}
		i = end + 2
	}
	return b.String(), nil
}

func thousands(n uint64) string {
	s := strconv.FormatUint(n, 10)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + (len(s)-1)/3)
	head := len(s) % 3
	if head == 0 {
		head = 3
	}
	b.WriteString(s[:head])
	for i := head; i < len(s); i += 3 {
		b.WriteByte(',')
		b.WriteString(s[i : i+3])
	}
	return b.String()
}
