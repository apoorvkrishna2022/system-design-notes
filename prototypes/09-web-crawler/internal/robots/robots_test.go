package robots

import "testing"

func TestRules(t *testing.T) {
	p := Parse("User-agent: other\nDisallow: /\n\nUser-agent: *\nDisallow: /p/\nAllow: /p/ok\nDisallow: /*.pdf$\n", "learnbot")
	for path, want := range map[string]bool{"/": true, "/p/x": false, "/p/ok": true, "/a.pdf": false, "/a.pdf.html": true} {
		if p.Allowed(path) != want {
			t.Error(path, want)
		}
	}
	if !FromResponse(404, nil, "x").Allowed("/x") || FromResponse(503, nil, "x").Allowed("/x") {
		t.Error("status handling")
	}
}
