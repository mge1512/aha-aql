// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd

package main

// Values, the JSON text of results, the comparison form of text, timestamps,
// the order of values and the conversion of HTML to plain text.

import (
	"bytes"
	"encoding/json"
	"html"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// A value of a record or a row is nil (Null), string, float64 or bool.

// Obj is a JSON object whose members keep their order.
type Obj struct {
	keys []string
	vals map[string]any
}

func newObj() *Obj { return &Obj{vals: map[string]any{}} }

// Set sets a member; a new member goes to the end.
func (o *Obj) Set(k string, v any) {
	if _, ok := o.vals[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.vals[k] = v
}

func (o *Obj) Has(k string) bool { _, ok := o.vals[k]; return ok }
func (o *Obj) Get(k string) any  { return o.vals[k] }
func (o *Obj) Keys() []string    { return o.keys }

// jsonText writes a value as JSON text without white space outside strings.
func jsonText(v any) string {
	var b bytes.Buffer
	writeJSON(&b, v)
	return b.String()
}

func writeJSON(b *bytes.Buffer, v any) {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case *Obj:
		b.WriteByte('{')
		for i, k := range x.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			writeString(b, k)
			b.WriteByte(':')
			writeJSON(b, x.vals[k])
		}
		b.WriteByte('}')
	case []any:
		b.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			writeJSON(b, e)
		}
		b.WriteByte(']')
	case []string:
		b.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			writeString(b, e)
		}
		b.WriteByte(']')
	case []*Obj:
		b.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			writeJSON(b, e)
		}
		b.WriteByte(']')
	case string:
		writeString(b, x)
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case float64:
		b.WriteString(formatNumber(x))
	case int:
		b.WriteString(strconv.Itoa(x))
	case json.Number:
		b.WriteString(x.String())
	default:
		raw, _ := json.Marshal(x)
		b.Write(raw)
	}
}

func writeString(b *bytes.Buffer, s string) {
	var tmp bytes.Buffer
	enc := json.NewEncoder(&tmp)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	b.Write(bytes.TrimRight(tmp.Bytes(), "\n"))
}

// formatNumber writes a whole number without decimals.
func formatNumber(f float64) string {
	if f == math.Trunc(f) && math.Abs(f) < 1e15 {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func round2(f float64) float64 {
	if f == math.Trunc(f) {
		return f
	}
	return math.Round(f*100) / 100
}

// toNumber reads a value as a number.
func toNumber(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return 0, false
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
			return 0, false
		}
		return f, true
	}
	return 0, false
}

// textOf gives the text of a value.
func textOf(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		return formatNumber(x)
	case bool:
		if x {
			return "true"
		}
		return "false"
	case json.Number:
		return x.String()
	}
	return jsonText(v)
}

var typographic = strings.NewReplacer("\u2018", "'", "\u2019", "'", "\u201a", "'", "\u201b", "'", "\u2032", "'",
	"\u201c", "\"", "\u201d", "\"", "\u201e", "\"", "\u201f", "\"", "\u00a0", " ")

// cform is the comparison form of a text.
func cform(s string) string {
	return strings.ToLower(strings.TrimSpace(typographic.Replace(s)))
}

func textEq(a, b string) bool { return cform(a) == cform(b) }

// isEmptyValue: null or empty text.
func isEmptyValue(v any) bool {
	if v == nil {
		return true
	}
	if s, ok := v.(string); ok && s == "" {
		return true
	}
	return false
}

var reDate = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)

// isCalendarDay reports a DateText that is a day of the calendar.
func isCalendarDay(s string) bool {
	if !reDate.MatchString(s) {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

var reTimestamp = regexp.MustCompile(`^([0-9]{4}-[0-9]{2}-[0-9]{2})[T ]([0-9]{2}):([0-9]{2})(:([0-9]{2})(\.([0-9]+))?)?(Z|[+-][0-9]{2}:[0-9]{2})?$`)

// parseTimestamp reads a timestamp of the spec: a DateText, T or a space,
// hh:mm, optionally :ss and a fraction, and optionally Z or an offset.
func parseTimestamp(s string) (time.Time, bool) {
	m := reTimestamp.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil || !isCalendarDay(m[1]) {
		return time.Time{}, false
	}
	hh, _ := strconv.Atoi(m[2])
	mm, _ := strconv.Atoi(m[3])
	ss := 0
	if m[5] != "" {
		ss, _ = strconv.Atoi(m[5])
	}
	if hh > 23 || mm > 59 || ss > 60 {
		return time.Time{}, false
	}
	nanos := 0
	if m[7] != "" {
		frac := m[7]
		if len(frac) > 9 {
			frac = frac[:9]
		}
		frac += strings.Repeat("0", 9-len(frac))
		nanos, _ = strconv.Atoi(frac)
	}
	d, _ := time.Parse("2006-01-02", m[1])
	loc := time.UTC
	if z := m[8]; z != "" && z != "Z" {
		oh, _ := strconv.Atoi(z[1:3])
		om, _ := strconv.Atoi(z[4:6])
		off := oh*3600 + om*60
		if z[0] == '-' {
			off = -off
		}
		loc = time.FixedZone("", off)
	}
	return time.Date(d.Year(), d.Month(), d.Day(), hh, mm, ss, nanos, loc), true
}

func isTimestamp(s string) bool { _, ok := parseTimestamp(s); return ok }

// dayUTC gives the day of a timestamp in UTC, or the first 10 characters.
func dayUTC(s string) string {
	if t, ok := parseTimestamp(s); ok {
		return t.UTC().Format("2006-01-02")
	}
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

func first10(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

// naturalCompare compares two texts by their comparison form; runs of
// digits at the same place are compared as numbers.
func naturalCompare(a, b string) int {
	ca, cb := []rune(cform(a)), []rune(cform(b))
	i, j := 0, 0
	for i < len(ca) && j < len(cb) {
		if unicode.IsDigit(ca[i]) && unicode.IsDigit(cb[j]) {
			si := i
			for i < len(ca) && unicode.IsDigit(ca[i]) {
				i++
			}
			sj := j
			for j < len(cb) && unicode.IsDigit(cb[j]) {
				j++
			}
			na := strings.TrimLeft(string(ca[si:i]), "0")
			nb := strings.TrimLeft(string(cb[sj:j]), "0")
			if len(na) != len(nb) {
				if len(na) < len(nb) {
					return -1
				}
				return 1
			}
			if na != nb {
				if na < nb {
					return -1
				}
				return 1
			}
			continue
		}
		if ca[i] != cb[j] {
			if ca[i] < cb[j] {
				return -1
			}
			return 1
		}
		i++
		j++
	}
	switch {
	case len(ca)-i < len(cb)-j:
		return -1
	case len(ca)-i > len(cb)-j:
		return 1
	}
	return strings.Compare(a, b)
}

// orderCompare is the order of build-rows, step 4, for two values that both
// have a value: numbers before text.
func orderCompare(a, b any) int {
	fa, oka := a.(float64)
	fb, okb := b.(float64)
	switch {
	case oka && okb:
		if fa < fb {
			return -1
		}
		if fa > fb {
			return 1
		}
		return 0
	case oka:
		return -1
	case okb:
		return 1
	}
	return naturalCompare(textOf(a), textOf(b))
}

// ---------------------------------------------------------------------
// HTML to plain text (convert-record, step 2 a)

var (
	reBreakTag = regexp.MustCompile(`(?i)<br\s*/?>|</(p|li|h[1-6]|div|tr|blockquote|pre|ul|ol|table|section|article|header|footer|dd|dt)\s*>`)
	reAnyTag   = regexp.MustCompile(`(?s)<[^>]*>`)
	reSpaces   = regexp.MustCompile(`[ \t\f\r\v\x{00a0}]+`)
)

func htmlToText(s string) string {
	s = reBreakTag.ReplaceAllString(s, "\n")
	s = reAnyTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	var lines []string
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(reSpaces.ReplaceAllString(l, " "))
		if l != "" {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n")
}

// quote writes a value of the statement as a statement writes it.
func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// joinList joins entries with a comma and a space; at most MaxListed.
func joinLimited(items []string) string {
	if len(items) > maxListed {
		return strings.Join(items[:maxListed], ", ") + ", and " + strconv.Itoa(len(items)-maxListed) + " more"
	}
	return strings.Join(items, ", ")
}

func sortedStrings(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

// splitCommas splits a text at commas; white space around a part is
// removed and an empty part is left out.
func splitCommas(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
