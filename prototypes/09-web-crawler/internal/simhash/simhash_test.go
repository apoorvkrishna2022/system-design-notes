package simhash

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

func doc(seed uint64) string {
	r := rand.New(rand.NewPCG(seed, 1))
	var b strings.Builder
	for i := 0; i < 300; i++ {
		fmt.Fprintf(&b, "w%d ", r.IntN(100))
	}
	return b.String()
}

func TestSimilarTextsAreClose(t *testing.T) {
	a := doc(1)
	if d := Distance(Of(a), Of(a+" extra")); d > 3 {
		t.Fatal("near duplicates too far apart:", d)
	}
	if d := Distance(Of(a), Of(doc(2))); d < 10 {
		t.Fatal("unrelated documents too close:", d)
	}
}

func TestBoilerplateDoesNotMakePagesMatch(t *testing.T) {
	// One phrase repeated far more often than any real content.
	menu := strings.Repeat("more ", 1000)
	if d := Distance(Of(doc(1)+menu), Of(doc(2)+menu)); d < 10 {
		t.Fatal("shared boilerplate made different pages match:", d)
	}
}
