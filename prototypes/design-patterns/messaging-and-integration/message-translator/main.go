// Message translator: three payment providers, one internal event shape.
package main

import (
	"encoding/json"
	"fmt"
	"strconv"
)

var inbox = []struct{ provider, raw string }{
	{"alpha", `{"data":{"id":"a-1","amount":1999,"currency":"usd","status":"succeeded"}}`},
	{"beta", `{"txn_ref":"b-7","total":"19.99","ccy":"USD","state":"PAID"}`},
	{"gamma", `g-3|1999|USD|00`},
	{"delta", `<xml/>`},
}

// naiveTotal is the pain: business code digs through every format itself and
// converts money with floats.
func naiveTotal() (cents int64) {
	var alpha struct{ Data struct{ Amount int64 } }
	json.Unmarshal([]byte(inbox[0].raw), &alpha)
	var beta struct{ Total string }
	json.Unmarshal([]byte(inbox[1].raw), &beta)
	f, _ := strconv.ParseFloat(beta.Total, 64)
	return alpha.Data.Amount + int64(f*100) // gamma was forgotten
}

func main() {
	fmt.Println("WITHOUT translator: 3 payments of 19.99")
	fmt.Printf("  total computed by business code: %d cents (correct: 5997)\n\n", naiveTotal())

	fmt.Println("WITH translator")
	var total int64
	for _, m := range inbox {
		e, err := Translate(m.provider, []byte(m.raw))
		if err != nil {
			fmt.Printf("  rejected to the invalid-message channel: %v\n", err)
			continue
		}
		total += e.Minor
		fmt.Printf("  %+v\n", e)
	}
	fmt.Printf("  total: %d cents\n", total)
}
