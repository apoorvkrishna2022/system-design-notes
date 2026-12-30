package main

import (
	"maps"
	"slices"
)

func other(t Triple, e string) string {
	if t.Subject == e {
		return t.Object
	}
	return t.Subject
}

// neighbourhood walks breadth-first and returns every edge within `hops` steps.
// This is what lets "local" search follow a chain no single document states.
func neighbourhood(g GraphRepository, start string, hops int) []Triple {
	seen := map[string]bool{start: true}
	added := map[Triple]bool{}
	var out []Triple
	frontier := []string{start}
	for range hops {
		var next []string
		for _, e := range frontier {
			for _, t := range g.EdgesOf(e) {
				if !added[t] {
					added[t] = true
					out = append(out, t)
				}
				if n := other(t, e); !seen[n] {
					seen[n] = true
					next = append(next, n)
				}
			}
		}
		frontier = next
	}
	return out
}

// communities groups densely linked entities by label propagation: each entity
// repeatedly adopts the most common label among its neighbours. (The GraphRAG
// paper uses Leiden, a stronger method; this one fits on a screen.)
func communities(g GraphRepository) [][]string {
	label := map[string]string{}
	for _, e := range g.Entities() {
		label[e] = e
	}
	for range 20 { // bounded: propagation can oscillate
		changed := false
		for _, e := range g.Entities() {
			votes := map[string]int{label[e]: 1}
			for _, t := range g.EdgesOf(e) {
				votes[label[other(t, e)]]++
			}
			best := "" // ties go to the smallest label, so runs are repeatable
			for _, l := range slices.Sorted(maps.Keys(votes)) {
				if best == "" || votes[l] > votes[best] {
					best = l
				}
			}
			if best != label[e] {
				label[e], changed = best, true
			}
		}
		if !changed {
			break
		}
	}
	groups := map[string][]string{}
	for _, e := range g.Entities() {
		groups[label[e]] = append(groups[label[e]], e)
	}
	var out [][]string
	for _, l := range slices.Sorted(maps.Keys(groups)) {
		out = append(out, groups[l])
	}
	return out
}
