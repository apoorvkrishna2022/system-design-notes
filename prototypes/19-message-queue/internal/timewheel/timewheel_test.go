package timewheel

import "testing"

func TestFiresOnTime(t *testing.T) {
	w := New(8, 3)
	w.Advance(5) // start unaligned
	fired := map[int64]int64{}
	for d := int64(1); d <= 2000; d++ { // beyond the wheel's range of 512 too
		w.Schedule(d, func() { fired[d] = w.Now() - 5 })
	}
	w.Advance(2100)
	for d := int64(1); d <= 2000; d++ {
		if fired[d] != d {
			t.Fatalf("delay %d fired at %d", d, fired[d])
		}
	}
	if w.Pending() != 0 {
		t.Fatal("timers left")
	}
}
