package main

import (
	"strings"
	"testing"
)

func TestNoLeakNoMassAssignment(t *testing.T) {
	s := &users{}
	h := dtoHandler(s)
	if got := call(h, `{"email":"e@x.io","IsAdmin":true}`); !strings.HasPrefix(got, "400") || len(s.list) != 0 {
		t.Fatal(got)
	}
	got := call(h, `{"first_name":"A","email":"a@x.io"}`)
	if !strings.HasPrefix(got, "201") || strings.Contains(strings.ToLower(got), "hash") || strings.Contains(got, "Admin") {
		t.Fatal(got)
	}
	if !strings.Contains(got, `"display_name":"A"`) {
		t.Fatal(got)
	}
	if got := call(h, `{"email":"nope"}`); !strings.HasPrefix(got, "422") {
		t.Fatal(got)
	}
}
