package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// PaymentEvent is the canonical model: the only shape business code sees.
type PaymentEvent struct {
	Provider  string
	Reference string
	Minor     int64 // cents
	Currency  string
	Paid      bool
}

// Translator converts one provider's wire format into the canonical model.
type Translator func(raw []byte) (PaymentEvent, error)

var ErrUnknownFormat = errors.New("no translator for provider")

// Translators is the whole integration surface: N providers need N functions.
var Translators = map[string]Translator{
	"alpha": translateAlpha,
	"beta":  translateBeta,
	"gamma": translateGamma,
}

func Translate(provider string, raw []byte) (PaymentEvent, error) {
	t, ok := Translators[provider]
	if !ok {
		return PaymentEvent{}, fmt.Errorf("%w %q", ErrUnknownFormat, provider)
	}
	e, err := t(raw)
	if err != nil {
		return PaymentEvent{}, fmt.Errorf("%s: %w", provider, err)
	}
	if e.Reference == "" || e.Currency == "" || e.Minor <= 0 {
		return PaymentEvent{}, fmt.Errorf("%s: incomplete event", provider)
	}
	e.Provider = provider
	return e, nil
}

// alpha: nested JSON, amount already in cents.
func translateAlpha(raw []byte) (PaymentEvent, error) {
	var in struct {
		Data struct {
			ID, Currency, Status string
			Amount               int64
		}
	}
	err := json.Unmarshal(raw, &in)
	d := in.Data
	return PaymentEvent{Reference: d.ID, Minor: d.Amount, Currency: strings.ToUpper(d.Currency), Paid: d.Status == "succeeded"}, err
}

// beta: flat JSON, amount as a decimal STRING in major units.
func translateBeta(raw []byte) (PaymentEvent, error) {
	var in struct {
		TxnRef string `json:"txn_ref"`
		Total  string `json:"total"`
		Ccy    string `json:"ccy"`
		State  string `json:"state"`
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		return PaymentEvent{}, err
	}
	minor, err := parseMinor(in.Total)
	return PaymentEvent{Reference: in.TxnRef, Minor: minor, Currency: in.Ccy, Paid: in.State == "PAID"}, err
}

// gamma: a pipe-separated line from an old bank system.
func translateGamma(raw []byte) (PaymentEvent, error) {
	f := strings.Split(string(raw), "|")
	if len(f) != 4 {
		return PaymentEvent{}, fmt.Errorf("want 4 fields, got %d", len(f))
	}
	minor, err := strconv.ParseInt(f[1], 10, 64)
	return PaymentEvent{Reference: f[0], Minor: minor, Currency: f[2], Paid: f[3] == "00"}, err
}

// parseMinor turns "19.99" into 1999 without floating point, which would give
// 1998 for some inputs. It assumes a two-decimal currency.
func parseMinor(s string) (int64, error) {
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" || len(frac) > 2 || strings.ContainsAny(s, "+-") {
		return 0, fmt.Errorf("bad amount %q", s)
	}
	return strconv.ParseInt(whole+frac+strings.Repeat("0", 2-len(frac)), 10, 64)
}
