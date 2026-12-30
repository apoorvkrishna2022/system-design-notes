// Package htmlparse is a tiny forgiving HTML tokenizer. Real pages are often
// broken, so it never fails: it walks the bytes, treats what follows "<" as a
// tag and copes with unclosed tags and quotes. Comments and scripts are
// skipped, so links inside them are not followed.
package htmlparse

import "strings"

type Document struct {
	Links  []string
	Images []string
	Text   string // visible text, used to detect duplicates
}

func Parse(src string) Document {
	var d Document
	var text strings.Builder
	for i := 0; i < len(src); {
		if src[i] != '<' {
			end := strings.IndexByte(src[i:], '<')
			if end < 0 {
				end = len(src) - i
			}
			text.WriteString(src[i:i+end] + " ")
			i += end
			continue
		}
		if strings.HasPrefix(src[i:], "<!--") {
			i = skipPast(src, i+4, "-->")
			continue
		}
		name, attrs, next := readTag(src, i+1)
		i = next
		switch name {
		case "a":
			if v := attrs["href"]; v != "" {
				d.Links = append(d.Links, v)
			}
		case "img":
			if v := attrs["src"]; v != "" {
				d.Images = append(d.Images, v)
			}
		case "script", "style":
			i = skipPast(src, i, "</"+name+">")
		}
	}
	d.Text = strings.Join(strings.Fields(text.String()), " ")
	return d
}

func skipPast(src string, from int, marker string) int {
	if k := strings.Index(src[from:], marker); k >= 0 {
		return from + k + len(marker)
	}
	return len(src)
}

func isSpace(c byte) bool { return c == ' ' || c == '\n' || c == '\t' || c == '\r' }

// readTag parses from just after "<" and returns the position after ">".
func readTag(src string, i int) (name string, attrs map[string]string, next int) {
	attrs = map[string]string{}
	word := func() string { // reads up to a space, "=" or ">"
		start := i
		for i < len(src) && !isSpace(src[i]) && src[i] != '=' && src[i] != '>' {
			i++
		}
		return strings.ToLower(src[start:i])
	}
	space := func() {
		for i < len(src) && isSpace(src[i]) {
			i++
		}
	}
	name = word()
	for i < len(src) {
		space()
		if i >= len(src) || src[i] == '>' {
			return name, attrs, min(i+1, len(src))
		}
		key := word()
		space()
		if i >= len(src) || src[i] != '=' {
			continue
		}
		i++
		space()
		start, quote := i, byte(0)
		if i < len(src) && (src[i] == '"' || src[i] == '\'') {
			quote, start = src[i], i+1
			i++
		}
		for i < len(src) && (quote != 0 && src[i] != quote || quote == 0 && !isSpace(src[i]) && src[i] != '>') {
			i++
		}
		attrs[key] = src[start:i]
		if quote != 0 && i < len(src) {
			i++
		}
	}
	return name, attrs, i
}
