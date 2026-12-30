package urlnorm

import "testing"

func TestOnlyTheDefaultPortIsDropped(t *testing.T) {
	for in, want := range map[string]string{
		"http://a.test:80/":   "a.test",
		"https://a.test:443/": "a.test",
		"http://a.test:443/":  "a.test:443",
		"https://a.test:80/":  "a.test:80",
	} {
		if _, host, _ := Normalize(in, in); host != want {
			t.Errorf("%s: host %q, want %q", in, host, want)
		}
	}
}
