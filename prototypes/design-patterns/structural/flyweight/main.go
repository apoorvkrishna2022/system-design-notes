// Demo of the Flyweight pattern: keeping access-log events in memory.
package main

import (
	"fmt"
	"runtime"
	"strings"
)

// line builds one raw log line. Every call allocates fresh bytes, exactly as
// reading from a socket would.
func line(i int) string {
	os := []string{"android", "ios", "linux", "windows"}[i%4]
	return fmt.Sprintf("Mozilla/5.0 (compatible; ShopApp/%d.0; %s) Engine/537.36 Mobile|%s|ap-south-%d",
		i%25, os, os, i%3)
}

func parse(l string) (ua, os, region string) {
	ua, rest, _ := strings.Cut(l, "|")
	os, region, _ = strings.Cut(rest, "|")
	return ua, os, region
}

// heapGrowth measures the live heap retained by whatever build returns.
func heapGrowth(build func() any) uint64 {
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	keep := build()
	runtime.GC()
	runtime.ReadMemStats(&b)
	runtime.KeepAlive(keep)
	return b.HeapAlloc - min(a.HeapAlloc, b.HeapAlloc)
}

func main() {
	const n = 200_000
	fmt.Printf("%d log events held in memory\n\n", n)

	fat := heapGrowth(func() any {
		ev := make([]EventFat, n)
		for i := range ev {
			ua, os, region := parse(line(i))
			ev[i] = EventFat{Client{ua, os, region}, 200, int32(i)}
		}
		return ev
	})
	fmt.Printf("WITHOUT flyweight: %6.1f MB (each event keeps its own log line alive)\n", float64(fat)/1e6)

	f := NewFactory()
	lean := heapGrowth(func() any {
		ev := make([]Event, n)
		for i := range ev {
			ev[i] = Event{f.Get(parse(line(i))), 200, int32(i)}
		}
		return ev
	})
	fmt.Printf("WITH flyweight:    %6.1f MB, %d shared Client objects\n", float64(lean)/1e6, f.Len())
	fmt.Printf("saving: %.1fx\n", float64(fat)/float64(lean))
	runtime.KeepAlive(f)
}
