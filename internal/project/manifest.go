package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/stubbedev/zsh-fzf-npm-run/internal/item"
)

const (
	keyCommand     = "command"
	keyDescription = "description"
	keyName        = "name"
)

var errNotObject = errors.New("not a JSON object")

func parseTop(raw []byte) (map[string]json.RawMessage, error) {
	if !utf8.Valid(raw) {
		return nil, errors.New("not UTF-8")
	}
	var top map[string]json.RawMessage
	if json.Unmarshal(raw, &top) == nil {
		return top, nil
	}
	if err := json.Unmarshal(stripJSONC(raw), &top); err != nil {
		return nil, err
	}
	return top, nil
}

func entries(raw []byte, field string) ([]item.Item, error) {
	top, err := parseTop(raw)
	if err != nil {
		return nil, err
	}
	obj, ok := top[field]
	if !ok {
		return nil, nil
	}
	members, err := orderedMembers(obj)
	if errors.Is(err, errNotObject) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading %q: %w", field, err)
	}
	items := make([]item.Item, len(members))
	for i, m := range members {
		desc, err := describe(m.value)
		if err != nil {
			return nil, fmt.Errorf("reading %q.%q: %w", field, m.key, err)
		}
		items[i] = item.Item{Name: m.key, Desc: desc}
	}
	return items, nil
}

func packageName(raw []byte) (string, bool) {
	var top map[string]json.RawMessage
	if !utf8.Valid(raw) || json.Unmarshal(raw, &top) != nil {
		return "", false
	}
	return stringValue(top[keyName])
}

type member struct {
	key   string
	value json.RawMessage
}

func orderedMembers(raw json.RawMessage) ([]member, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if tok != json.Delim('{') {
		return nil, errNotObject
	}
	var members []member
	index := map[string]int{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, _ := tok.(string)
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil, err
		}
		if i, ok := index[key]; ok {
			members[i].value = value
			continue
		}
		index[key] = len(members)
		members = append(members, member{key: key, value: value})
	}
	return members, nil
}

func stringValue(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 || raw[0] != '"' {
		return "", false
	}
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return "", false
	}
	return s, true
}

func describe(raw json.RawMessage) (string, error) {
	if s, ok := stringValue(raw); ok {
		return s, nil
	}
	if raw[0] == '{' {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			return "", err
		}
		chosen, ok := fields[keyCommand]
		if !ok {
			chosen, ok = fields[keyDescription]
		}
		if ok {
			if s, isString := stringValue(chosen); isString {
				return s, nil
			}
		}
	}
	var out strings.Builder
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := writeCompact(&out, dec); err != nil {
		return "", err
	}
	return out.String(), nil
}

func writeCompact(out *strings.Builder, dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	switch v := tok.(type) {
	case json.Delim:
		if v == '[' {
			return writeArray(out, dec)
		}
		return writeObject(out, dec)
	case string:
		writeString(out, v)
	case json.Number:
		return writeNumber(out, v)
	case bool:
		out.WriteString(strconv.FormatBool(v))
	case nil:
		out.WriteString("null")
	}
	return nil
}

func writeArray(out *strings.Builder, dec *json.Decoder) error {
	out.WriteByte('[')
	for first := true; dec.More(); first = false {
		if !first {
			out.WriteByte(',')
		}
		if err := writeCompact(out, dec); err != nil {
			return err
		}
	}
	out.WriteByte(']')
	_, err := dec.Token()
	return err
}

func writeObject(out *strings.Builder, dec *json.Decoder) error {
	var keys, values []string
	index := map[string]int{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		key, _ := tok.(string)
		var value strings.Builder
		if err := writeCompact(&value, dec); err != nil {
			return err
		}
		if i, ok := index[key]; ok {
			values[i] = value.String()
			continue
		}
		index[key] = len(keys)
		keys = append(keys, key)
		values = append(values, value.String())
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	out.WriteByte('{')
	for i, key := range keys {
		if i > 0 {
			out.WriteByte(',')
		}
		writeString(out, key)
		out.WriteByte(':')
		out.WriteString(values[i])
	}
	out.WriteByte('}')
	return nil
}

const hexDigits = "0123456789abcdef"

func writeString(out *strings.Builder, s string) {
	out.WriteByte('"')
	for i := range len(s) {
		c := s[i]
		switch c {
		case '"':
			out.WriteString(`\"`)
		case '\\':
			out.WriteString(`\\`)
		case '\b':
			out.WriteString(`\b`)
		case '\f':
			out.WriteString(`\f`)
		case '\n':
			out.WriteString(`\n`)
		case '\r':
			out.WriteString(`\r`)
		case '\t':
			out.WriteString(`\t`)
		default:
			if c < 0x20 {
				out.WriteString(`\u00`)
				out.WriteByte(hexDigits[c>>4])
				out.WriteByte(hexDigits[c&0xf])
				continue
			}
			out.WriteByte(c)
		}
	}
	out.WriteByte('"')
}

func writeNumber(out *strings.Builder, n json.Number) error {
	text := n.String()
	if !strings.ContainsAny(text, ".eE") && text != "-0" {
		if u, err := strconv.ParseUint(text, 10, 64); err == nil {
			out.WriteString(strconv.FormatUint(u, 10))
			return nil
		}
		if i, err := strconv.ParseInt(text, 10, 64); err == nil {
			out.WriteString(strconv.FormatInt(i, 10))
			return nil
		}
	}
	f, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return fmt.Errorf("number %s: %w", text, err)
	}
	writeFloat(out, f)
	return nil
}

func writeFloat(out *strings.Builder, f float64) {
	if f == 0 {
		if math.Signbit(f) {
			out.WriteString("-0.0")
			return
		}
		out.WriteString("0.0")
		return
	}
	if f < 0 {
		out.WriteByte('-')
		f = -f
	}
	sci := strconv.FormatFloat(f, 'e', -1, 64)
	mantissa, exp, _ := strings.Cut(sci, "e")
	digits := strings.Replace(mantissa, ".", "", 1)
	e, _ := strconv.Atoi(exp)
	length := len(digits)
	point := e + 1
	switch {
	case point >= length && point <= 16:
		out.WriteString(digits)
		out.WriteString(strings.Repeat("0", point-length))
		out.WriteString(".0")
	case point > 0 && point <= 16:
		out.WriteString(digits[:point])
		out.WriteByte('.')
		out.WriteString(digits[point:])
	case point > -5 && point <= 0:
		out.WriteString("0.")
		out.WriteString(strings.Repeat("0", -point))
		out.WriteString(digits)
	default:
		out.WriteString(digits[:1])
		if length > 1 {
			out.WriteByte('.')
			out.WriteString(digits[1:])
		}
		out.WriteByte('e')
		if e > 0 {
			out.WriteByte('+')
		}
		out.WriteString(strconv.Itoa(e))
	}
}
