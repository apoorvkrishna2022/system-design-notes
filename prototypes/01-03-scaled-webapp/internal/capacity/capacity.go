// Package capacity is the chapter 2 back-of-the-envelope calculator.
package capacity

import (
	"fmt"
	"io"
	"math"
)

// Inputs are the assumptions you write down first (chapter 2). Defaults are
// the chapter's Twitter example.
type Inputs struct {
	MAU           float64
	DAURatio      float64
	WritesPerUser float64 // per day
	ReadsPerUser  float64 // per day
	MediaRatio    float64
	TextBytes     float64 // text + ids + metadata per post
	MediaBytes    float64
	Years         float64
	PeakFactor    float64
	Replicas      float64 // copies of every byte
	ServerQPS     float64 // what one web server can do
}

func TwitterExample() Inputs {
	return Inputs{MAU: 300e6, DAURatio: 0.5, WritesPerUser: 2, ReadsPerUser: 100,
		MediaRatio: 0.1, TextBytes: 64 + 140, MediaBytes: 1e6, Years: 5,
		PeakFactor: 2, Replicas: 3, ServerQPS: 1000}
}

type Estimate struct {
	DAU, WriteQPS, ReadQPS, PeakWriteQPS, PeakReadQPS float64
	TextPerDay, MediaPerDay, MediaTotal, TotalStored  float64
	Ingress, Egress                                   float64 // bytes/second
	CacheBytes                                        float64
	WebServers                                        float64
}

const daySeconds = 86400

func (in Inputs) Estimate() Estimate {
	var e Estimate
	e.DAU = in.MAU * in.DAURatio
	writes := e.DAU * in.WritesPerUser
	reads := e.DAU * in.ReadsPerUser
	e.WriteQPS, e.ReadQPS = writes/daySeconds, reads/daySeconds
	e.PeakWriteQPS, e.PeakReadQPS = e.WriteQPS*in.PeakFactor, e.ReadQPS*in.PeakFactor
	e.TextPerDay = writes * in.TextBytes
	e.MediaPerDay = writes * in.MediaRatio * in.MediaBytes
	e.MediaTotal = e.MediaPerDay * 365 * in.Years
	e.TotalStored = (e.TextPerDay*365*in.Years + e.MediaTotal) * in.Replicas
	e.Ingress = (e.TextPerDay + e.MediaPerDay) / daySeconds
	e.Egress = e.ReadQPS * (in.TextBytes + in.MediaRatio*in.MediaBytes)
	// 80/20 rule: keep the hottest 20% of one day's posts' text in memory.
	e.CacheBytes = 0.2 * e.TextPerDay
	// +1 so losing one server at peak is survivable (N+1 redundancy).
	e.WebServers = math.Ceil((e.PeakReadQPS+e.PeakWriteQPS)/in.ServerQPS) + 1
	return e
}

// human formats bytes with decimal units, which is what estimates use.
func human(b float64) string {
	units := []string{"B", "KB", "MB", "GB", "TB", "PB", "EB"}
	i := 0
	for b >= 1000 && i < len(units)-1 {
		b /= 1000
		i++
	}
	return fmt.Sprintf("%.1f %s", b, units[i])
}

// downtimePerYear converts an availability such as 0.999 into seconds/year.
func DowntimePerYear(a float64) float64 { return (1 - a) * 365 * daySeconds }

// series: every component must be up. parallel: at least one copy must be up
// (assumes independent failures, which real systems only approximate).
func series(a ...float64) float64 {
	p := 1.0
	for _, x := range a {
		p *= x
	}
	return p
}
func parallel(a float64, n int) float64 { return 1 - math.Pow(1-a, float64(n)) }

func PrintEstimate(w io.Writer, in Inputs) {
	e := in.Estimate()
	fmt.Fprintf(w, "assumptions  MAU %.0fM, DAU %.0f%%, %.0f writes + %.0f reads per user/day, %.0f%% media of %s, keep %.0f years\n",
		in.MAU/1e6, in.DAURatio*100, in.WritesPerUser, in.ReadsPerUser, in.MediaRatio*100, human(in.MediaBytes), in.Years)
	fmt.Fprintf(w, "DAU          %.0fM\n", e.DAU/1e6)
	fmt.Fprintf(w, "write QPS    %.0f   peak %.0f\n", e.WriteQPS, e.PeakWriteQPS)
	fmt.Fprintf(w, "read QPS     %.0f   peak %.0f\n", e.ReadQPS, e.PeakReadQPS)
	fmt.Fprintf(w, "media        %s/day, %s in %.0f years\n", human(e.MediaPerDay), human(e.MediaTotal), in.Years)
	fmt.Fprintf(w, "stored       %s with %.0f copies\n", human(e.TotalStored), in.Replicas)
	fmt.Fprintf(w, "bandwidth    in %s/s, out %s/s (why media goes to a CDN)\n", human(e.Ingress), human(e.Egress))
	fmt.Fprintf(w, "cache        %s (20%% of a day's text)\n", human(e.CacheBytes))
	fmt.Fprintf(w, "web servers  %.0f at %.0f QPS each (peak, N+1)\n", e.WebServers, in.ServerQPS)
}

// PrintReference shows the availability and latency tables, with the
// availability figures computed rather than memorised.
func PrintReference(w io.Writer) {
	fmt.Fprintln(w, "\navailability     downtime per year")
	for _, a := range []float64{0.99, 0.999, 0.9999, 0.99999} {
		s := DowntimePerYear(a)
		fmt.Fprintf(w, "  %-12.10g %9.1f hours = %8.1f minutes\n", a*100, s/3600, s/60)
	}
	chain := series(0.999, 0.999, 0.999)
	fmt.Fprintf(w, "LB -> web -> DB in series, each 99.9%%:      %.3f%%\n", chain*100)
	fmt.Fprintf(w, "same with every tier doubled (in parallel): %.5f%%\n",
		series(parallel(0.999, 2), parallel(0.999, 2), parallel(0.999, 2))*100)
	fmt.Fprintln(w, "\nlatency (chapter 2): L1 0.5ns, L2 7ns, RAM 100ns, DC round trip 500us, SSD read 150us,")
	fmt.Fprintln(w, "disk seek 10ms, cross-region 150ms -> keep hot data in memory, avoid cross-region calls.")
}
