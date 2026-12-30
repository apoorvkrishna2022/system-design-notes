package main

// Payment is screened by fraud rules. All columns are NOT NULL, which keeps
// SQL's three-valued logic from diverging from the Go predicates.
type Payment struct {
	ID            string
	Cents         int
	Country       string
	AccountAgeDay int
	Verified      bool
}

func AmountOver(c int) Spec[Payment] {
	return New(func(p Payment) bool { return p.Cents > c }, "cents > ?", c)
}

func From(country string) Spec[Payment] {
	return New(func(p Payment) bool { return p.Country == country }, "country = ?", country)
}

func AccountYoungerThan(days int) Spec[Payment] {
	return New(func(p Payment) bool { return p.AccountAgeDay < days }, "account_age_days < ?", days)
}

func Verified() Spec[Payment] {
	return New(func(p Payment) bool { return p.Verified }, "verified")
}

// NeedsReview composes a new policy out of the small rules.
func NeedsReview() Spec[Payment] {
	return And(
		Not(Verified()),
		Or(AmountOver(50_000), And(AccountYoungerThan(7), From("XX"))),
	)
}
