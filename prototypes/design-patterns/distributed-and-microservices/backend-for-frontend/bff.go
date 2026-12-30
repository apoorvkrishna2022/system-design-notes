package main

import "encoding/json"

// Core services return everything they know; they serve many consumers.
type Product struct {
	ID, Name, Description string
	Specs                 map[string]string
	Images                []string
	PricePaise            int
}

type Review struct {
	Author, Text string
	Stars        int
}

type Catalog struct {
	Products map[string]Product
	Reviews  map[string][]Review
}

// GeneralAPI is the one-size-fits-all backend: the same payload for every client.
func GeneralAPI(c Catalog, id string) ([]byte, error) {
	return json.Marshal(struct {
		Product Product
		Reviews []Review
	}{c.Products[id], c.Reviews[id]})
}

// MobileBFF is owned by the mobile team: small screen, slow network.
func MobileBFF(c Catalog, id string) ([]byte, error) {
	p := c.Products[id]
	thumb := ""
	if len(p.Images) > 0 {
		thumb = p.Images[0]
	}
	return json.Marshal(struct {
		Name, Thumb string
		PricePaise  int
		Rating      float64
	}{p.Name, thumb, p.PricePaise, average(c.Reviews[id])})
}

// WebBFF is owned by the web team: full page, but only the first 3 reviews.
func WebBFF(c Catalog, id string) ([]byte, error) {
	r := c.Reviews[id]
	return json.Marshal(struct {
		Product    Product
		Rating     float64
		TopReviews []Review
		Total      int
	}{c.Products[id], average(r), r[:min(3, len(r))], len(r)})
}

func average(rs []Review) float64 {
	if len(rs) == 0 {
		return 0
	}
	sum := 0
	for _, r := range rs {
		sum += r.Stars
	}
	return float64(sum) / float64(len(rs))
}
