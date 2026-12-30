package main

// Account is the DOMAIN MODEL style: the object guards its own invariant
// (balance never below -overdraft), so every use case goes through one gate.
type Account struct {
	cents, overdraft int64
	frozen           bool
}

func NewAccount(cents, overdraft int64) *Account {
	return &Account{cents: cents, overdraft: overdraft}
}

func (a *Account) Balance() int64 { return a.cents }
func (a *Account) Freeze()        { a.frozen = true }

func (a *Account) Withdraw(cents int64) error {
	if a.frozen {
		return ErrFrozen
	}
	return a.debit(cents)
}

// ChargeFee is allowed on frozen accounts but still respects the limit.
func (a *Account) ChargeFee(cents int64) error { return a.debit(cents) }

func (a *Account) debit(cents int64) error {
	if cents <= 0 {
		return ErrAmount
	}
	if a.cents+a.overdraft < cents {
		return ErrFunds
	}
	a.cents -= cents
	return nil
}
