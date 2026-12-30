package polyline

import (
	"testing"

	"prototypes/18-maps-navigation/internal/domain"
)

// The worked example from the published algorithm description.
func TestKnownEncoding(t *testing.T) {
	got := Encode([]domain.Point{{Lat: 38.5, Lon: -120.2}, {Lat: 40.7, Lon: -120.95}, {Lat: 43.252, Lon: -126.453}})
	if got != "_p~iF~ps|U_ulLnnqC_mqNvxq`@" {
		t.Fatal(got)
	}
}
