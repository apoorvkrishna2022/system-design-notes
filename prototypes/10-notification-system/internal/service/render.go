package service

import (
	"fmt"
	"strings"
)

// render replaces every {{key}}. It scans once from left to right, so values
// supplied by a caller are never themselves expanded, and a missing key is an
// error rather than "Hi {{name}}" landing on a real phone.
func render(tmpl string, data map[string]string) (string, error) {
	var out strings.Builder
	for {
		open := strings.Index(tmpl, "{{")
		if open < 0 {
			out.WriteString(tmpl)
			return out.String(), nil
		}
		end := strings.Index(tmpl[open:], "}}")
		if end < 0 {
			return "", fmt.Errorf("unclosed {{ in template")
		}
		key := tmpl[open+2 : open+end]
		value, ok := data[key]
		if !ok {
			return "", fmt.Errorf("missing template value %q", key)
		}
		out.WriteString(tmpl[:open])
		out.WriteString(value)
		tmpl = tmpl[open+end+2:]
	}
}
