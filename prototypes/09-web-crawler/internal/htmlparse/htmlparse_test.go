package htmlparse

import (
	"slices"
	"testing"
)

func TestBrokenMarkup(t *testing.T) {
	d := Parse(`<A HREF='/one'>x</a><!-- <a href="/no"> --><script>"<a href=/no2>"</script><a href=/two><img src="i.png"><a href="/broken`)
	if !slices.Equal(d.Links, []string{"/one", "/two", "/broken"}) || len(d.Images) != 1 {
		t.Fatalf("%q %q", d.Links, d.Images)
	}
}
