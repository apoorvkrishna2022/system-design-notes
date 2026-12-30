package shared

import "testing"

func TestParseJSON(t *testing.T) {
	var v struct{ A int }
	if err := ParseJSON("sure: {\"a\": 1} done", &v); err != nil || v.A != 1 {
		t.Fatal(v, err)
	}
	for _, bad := range []string{"", "no", "}{", `{"b":1}`, `{"a":1} {"a":2}`, `{"a":"x"}`} {
		if ParseJSON(bad, &v) == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
