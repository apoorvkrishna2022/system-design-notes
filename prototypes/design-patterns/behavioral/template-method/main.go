// Template Method: one import pipeline, several bank statement formats.
package main

import (
	"fmt"
	"strings"
)

// WITHOUT: each bank got its own copy of the pipeline, and they drifted.
func naiveImportCSV(total *int, seen map[string]bool, raw string) {
	txns, _ := CSVBank{}.Parse(raw)
	for _, t := range txns {
		if !seen[t.Ref] {
			seen[t.Ref] = true
			*total += t.Cents
		}
	}
}

func naiveImportJSON(total *int, raw string) {
	txns, _ := JSONBank{}.Parse(raw)
	for _, t := range txns {
		*total += t.Cents // the duplicate check was never copied here
	}
}

var (
	csvFile  = "r1,500\nr2,700\nr1,500\n"
	jsonFile = `[{"ref":"j1","cents":300},{"ref":"","cents":50},{"ref":"j2","cents":-9}]`
)

func main() {
	fmt.Println("== WITHOUT: copy-pasted pipelines ==")
	total, seen := 0, map[string]bool{}
	naiveImportCSV(&total, seen, csvFile)
	naiveImportJSON(&total, jsonFile)
	naiveImportJSON(&total, jsonFile) // user uploads the same file again
	fmt.Println("total:", total, " <- duplicates and a negative row got in")

	fmt.Println("\n== WITH: fixed skeleton, pluggable parse step ==")
	l := &Ledger{}
	for _, job := range []struct {
		f   Format
		raw string
	}{
		{CSVBank{}, csvFile}, {JSONBank{}, jsonFile}, {JSONBank{}, jsonFile},
		{CSVBank{}, strings.Repeat("x", 3)},
	} {
		r, err := Import(l, job.f, job.raw)
		fmt.Printf("%-9s %+v err=%v\n", job.f.Name(), r, err)
	}
	fmt.Println("total:", l.Total)

	fmt.Println("\n== Go trap: embedding does not override ==")
	s := salesReport{}
	fmt.Println("s.Title() :", s.Title())
	fmt.Println("s.Render():", s.Render(), " <- still the base title")
}
