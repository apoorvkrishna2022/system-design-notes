package service

import (
	"math"
	"reflect"
	"testing"
)

// Example from the scikit-learn confusion matrix documentation.
func TestConfusionSklearnExample(t *testing.T) {
	l := []string{"0", "1", "2"}
	m, _ := Confusion(l, []string{"2", "0", "2", "2", "0", "1"}, []string{"0", "0", "2", "2", "0", "2"})
	want := [][]int{{2, 0, 0, 0}, {0, 0, 1, 0}, {1, 0, 2, 0}}
	if !reflect.DeepEqual(m.Count, want) {
		t.Fatalf("got %v", m.Count)
	}
}

// y_true=[0,1,2,0,1,2] y_pred=[0,2,1,0,0,1]: class 0 P=2/3 R=1 F1=.8, others 0.
func TestAveragesByHand(t *testing.T) {
	l := []string{"0", "1", "2"}
	m, _ := Confusion(l, []string{"0", "1", "2", "0", "1", "2"}, []string{"0", "2", "1", "0", "0", "1"})
	r := m.Evaluate()
	for name, p := range map[string][2]float64{
		"p0": {r.PerClass[0].Precision, 2.0 / 3}, "macroF1": {r.Macro.F1, 0.8 / 3},
		"microF1": {r.Micro.F1, 1.0 / 3}, "weightedF1": {r.Weighted.F1, 0.8 / 3}, "acc": {r.Accuracy, 1.0 / 3},
	} {
		if math.Abs(p[0]-p[1]) > 1e-9 {
			t.Errorf("%s = %v want %v", name, p[0], p[1])
		}
	}
}

func TestInvalidRepliesCountAgainstRecall(t *testing.T) {
	m, skipped := Confusion([]string{"a", "b"}, []string{"a", "a", "zzz"}, []string{"A.", "maybe a", "a"})
	r := m.Evaluate()
	if skipped != 1 || m.Count[0][2] != 1 || r.PerClass[0].Recall != 0.5 || r.PerClass[0].Precision != 1 {
		t.Fatalf("skipped=%d %v %+v", skipped, m.Count, r.PerClass[0])
	}
	if r.PerClass[1].F1 != 0 {
		t.Fatal("0/0 must be 0")
	}
}
