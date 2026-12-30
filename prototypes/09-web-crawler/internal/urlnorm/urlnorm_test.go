package urlnorm

import "testing"

func TestNormalize(t *testing.T) {
	got, host, ok := Normalize("http://A.test/x/y", "../z?b=2&a=1&utm_source=q#frag")
	if !ok || got != "http://a.test/z?a=1&b=2" || host != "a.test" {
		t.Fatal(got, host, ok)
	}
	if _, _, ok := Normalize("http://a.test/", "mailto:a@b.test"); ok {
		t.Fatal("mailto accepted")
	}
}
