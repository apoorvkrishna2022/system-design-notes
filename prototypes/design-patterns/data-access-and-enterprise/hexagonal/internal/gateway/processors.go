// Package gateway holds two driven adapters for port.Processor, standing in
// for two payment vendors with different APIs.
package gateway

import (
	"fmt"
	"sync"

	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/domain"
)

// Alpha takes integer cents and returns an error on decline.
type Alpha struct {
	mu      sync.Mutex
	refs    map[string]string
	Charges int
}

func (a *Alpha) Charge(key string, cents int64) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if ref, ok := a.refs[key]; ok {
		return ref, nil
	}
	if cents > 100_000 {
		return "", domain.ErrDeclined
	}
	if a.refs == nil {
		a.refs = map[string]string{}
	}
	a.Charges++
	a.refs[key] = fmt.Sprintf("alpha-%d", a.Charges)
	return a.refs[key], nil
}

// betaSDK imitates a vendor client with its own vocabulary.
type betaSDK struct{}

func (betaSDK) submit(amount, merchantRef string) (status int, id string) {
	if len(amount) > 7 {
		return 402, ""
	}
	return 200, "beta-" + merchantRef
}

// Beta translates between the port and the vendor's vocabulary.
type Beta struct{ sdk betaSDK }

func (b Beta) Charge(key string, cents int64) (string, error) {
	status, id := b.sdk.submit(fmt.Sprintf("%d.%02d", cents/100, cents%100), key)
	if status != 200 {
		return "", domain.ErrDeclined
	}
	return id, nil
}
