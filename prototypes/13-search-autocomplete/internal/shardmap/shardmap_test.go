package shardmap

import "testing"

func TestBalancedBeatsAlphabetical(t *testing.T) {
	load := map[string]float64{"aa": 40, "ab": 30, "ac": 30, "mm": 5, "zz": 5}
	max := func(m Map) (worst float64) {
		per := make([]float64, m.Shards())
		for k, v := range load {
			per[m.Shard(k)] += v
		}
		for _, v := range per {
			if v > worst {
				worst = v
			}
		}
		return
	}
	if b, a := max(Balanced(load, 3)), max(Alphabetical(3)); b >= a || b > 50 {
		t.Fatal(b, a)
	}
}
