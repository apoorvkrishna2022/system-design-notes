package main

import (
	"encoding/json"
	"testing"
)

func TestBFFShapesPerClient(t *testing.T) {
	c := demoCatalog()
	all, _ := GeneralAPI(c, "p1")
	mobile, _ := MobileBFF(c, "p1")
	web, _ := WebBFF(c, "p1")
	if !(len(mobile) < len(web) && len(web) < len(all)) {
		t.Fatalf("sizes mobile=%d web=%d general=%d", len(mobile), len(web), len(all))
	}
	var w struct {
		TopReviews []Review
		Total      int
	}
	if err := json.Unmarshal(web, &w); err != nil || len(w.TopReviews) != 3 || w.Total != 40 {
		t.Fatalf("web: %+v %v", w, err)
	}
	if _, err := MobileBFF(c, "missing"); err != nil {
		t.Fatal(err)
	}
}
