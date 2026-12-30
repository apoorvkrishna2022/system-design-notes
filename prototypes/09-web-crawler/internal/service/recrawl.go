package service

// Freshness: when to visit a page again. Revisiting everything at one rate
// wastes downloads on pages that never change and is too slow for pages that
// change constantly. The adaptive rule halves a page's interval when it changed
// since the last visit and doubles it when it did not.
//
// Time is counted in abstract ticks so the simulation is instant.

import "prototypes/09-web-crawler/internal/heap"

type visit struct {
	at, interval, page, version int
}

type FreshnessResult struct {
	Fetches int
	Stale   float64 // average fraction of pages whose stored copy was outdated
}

// SimulateRecrawl runs for ticks. changeEvery[i] is how often page i changes
// (0 = never). adaptive=false revisits every page every `fixed` ticks.
func SimulateRecrawl(changeEvery []int, ticks, fixed int, adaptive bool) FreshnessResult {
	version := func(page, t int) int {
		if changeEvery[page] == 0 {
			return 0
		}
		return t / changeEvery[page]
	}
	due := heap.New(func(a, b visit) bool { return a.at < b.at })
	stored := make([]int, len(changeEvery))
	for p := range changeEvery {
		due.Push(visit{interval: fixed, page: p})
	}
	var res FreshnessResult
	stale := 0
	for t := 0; t < ticks; t++ {
		for due.Len() > 0 && due.Peek().at <= t {
			v := due.Pop()
			now := version(v.page, t)
			res.Fetches++
			if adaptive && t > 0 {
				if now != v.version {
					v.interval = max(1, v.interval/2)
				} else {
					v.interval = min(64, v.interval*2)
				}
			}
			stored[v.page], v.version, v.at = now, now, t+v.interval
			due.Push(v)
		}
		for p := range changeEvery {
			if stored[p] != version(p, t) {
				stale++
			}
		}
	}
	res.Stale = float64(stale) / float64(ticks*len(changeEvery))
	return res
}
