package querylang

import "testing"

func TestRejectsBadInput(t *testing.T) {
	for _, bad := range []string{"", "sum(", "rate(m)", `m{a=1}`, "m > x", "m extra", "sum by (", `rate(m[zz])`} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("%q should not parse", bad)
		}
	}
	q, err := Parse(`sum by (region) (rate(req{env="prod",host!="a"}[5m])) > 2.5`)
	if err != nil || q.Agg != "sum" || q.Func != "rate" || len(q.Matchers) != 3 || q.Limit != 2.5 {
		t.Fatalf("%+v %v", q, err)
	}
}
