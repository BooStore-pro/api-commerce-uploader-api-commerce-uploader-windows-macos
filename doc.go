package main

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Record struct {
	Meta    map[string]string
	Content string
}

var metaRe = regexp.MustCompile(`(?is)<meta\s+name="([^"]+)"\s+content="([^"]*)"\s*/?>`)

const contentSeparator = "<!-- CONTENT SEPARATOR BELOW -->"

func metaValue(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		if x {
			return "1"
		}
		return "0"
	case float64:
		if x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return fmt.Sprint(x)
		}
		return string(b)
	}
}

func buildRecordHTML(rec Record, order []string) string {
	var b strings.Builder
	seen := map[string]bool{}
	write := func(k string) {
		v, ok := rec.Meta[k]
		if !ok || seen[k] {
			return
		}
		seen[k] = true
		b.WriteString(`<meta name="`)
		b.WriteString(html.EscapeString(k))
		b.WriteString(`" content="`)
		b.WriteString(html.EscapeString(v))
		b.WriteString("\">\n")
	}
	for _, k := range order {
		write(k)
	}
	var extra []string
	for k := range rec.Meta {
		if !seen[k] {
			extra = append(extra, k)
		}
	}
	sort.Strings(extra)
	for _, k := range extra {
		write(k)
	}
	b.WriteString(contentSeparator)
	b.WriteString("\n")
	b.WriteString(rec.Content)
	b.WriteString("\n")
	return b.String()
}

func parseRecordHTML(s string) Record {
	rec := Record{Meta: map[string]string{}}
	for _, m := range metaRe.FindAllStringSubmatch(s, -1) {
		rec.Meta[strings.TrimSpace(m[1])] = html.UnescapeString(m[2])
	}
	if i := strings.Index(s, contentSeparator); i >= 0 {
		rec.Content = strings.TrimSpace(s[i+len(contentSeparator):])
	}
	return rec
}

func coerceField(f Field, raw string) any {
	raw = strings.TrimSpace(raw)
	switch f.Type {
	case "int":
		if raw == "" {
			return 0
		}
		if n, err := strconv.Atoi(raw); err == nil {
			return n
		}
		if f, err := strconv.ParseFloat(raw, 64); err == nil {
			return int(f)
		}
		return 0
	case "bool":
		return raw == "1" || strings.EqualFold(raw, "true") || strings.EqualFold(raw, "yes")
	case "list", "json":
		if raw == "" {
			if f.Type == "list" {
				return []any{}
			}
			return nil
		}
		var v any
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			if f.Type == "list" {
				parts := strings.Split(raw, ",")
				out := make([]string, 0, len(parts))
				for _, p := range parts {
					if p = strings.TrimSpace(p); p != "" {
						out = append(out, p)
					}
				}
				return out
			}
			return raw
		}
		return v
	default:
		return raw
	}
}
