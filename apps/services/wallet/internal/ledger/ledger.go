// Package ledger is YakCloud's custodial double-entry wallet core: per (org,currency)
// available/held balances derived from an append-only set of operations, every mutation
// keyed by an idempotency reference. In-memory now; the Postgres journal is a drop-in
// behind the same methods (ADR-0008 / billing chapter).
package ledger

import (
	"errors"
	"fmt"
	"sync"
)

var (
	ErrInsufficientFunds = errors.New("ledger: insufficient funds")
	ErrHoldNotOpen       = errors.New("ledger: hold not open")
	ErrNonPositive       = errors.New("ledger: amount must be positive")
)

type acct struct{ org, currency string }

type hold struct {
	acct   acct
	amount int64
	open   bool
}

type Ledger struct {
	mu        sync.Mutex
	available map[acct]int64
	held      map[acct]int64
	holds     map[string]*hold
	refs      map[string]string // idempotency reference -> result token
	seq       int
}

func New() *Ledger {
	return &Ledger{
		available: map[acct]int64{},
		held:      map[acct]int64{},
		holds:     map[string]*hold{},
		refs:      map[string]string{},
	}
}

// Credit increases available balance. Idempotent on ref.
func (l *Ledger) Credit(org, currency string, amount int64, ref string) error {
	if amount <= 0 {
		return ErrNonPositive
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if ref != "" {
		if _, seen := l.refs["credit:"+ref]; seen {
			return nil
		}
		l.refs["credit:"+ref] = "ok"
	}
	l.available[acct{org, currency}] += amount
	return nil
}

// Hold reserves funds (available -> held) and returns a hold id. Idempotent on ref:
// a repeated ref returns the original hold id without reserving again.
func (l *Ledger) Hold(org, currency string, amount int64, ref string) (string, error) {
	if amount <= 0 {
		return "", ErrNonPositive
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if ref != "" {
		if id, seen := l.refs["hold:"+ref]; seen {
			return id, nil
		}
	}
	a := acct{org, currency}
	if l.available[a] < amount {
		return "", ErrInsufficientFunds
	}
	l.available[a] -= amount
	l.held[a] += amount
	l.seq++
	id := fmt.Sprintf("hold-%d", l.seq)
	l.holds[id] = &hold{acct: a, amount: amount, open: true}
	if ref != "" {
		l.refs["hold:"+ref] = id
	}
	return id, nil
}

// Capture consumes a hold (held -> spent). Terminal.
func (l *Ledger) Capture(id string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	h, ok := l.holds[id]
	if !ok || !h.open {
		return ErrHoldNotOpen
	}
	l.held[h.acct] -= h.amount
	h.open = false
	return nil
}

// Release returns a hold to available (compensation). Terminal.
func (l *Ledger) Release(id string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	h, ok := l.holds[id]
	if !ok || !h.open {
		return ErrHoldNotOpen
	}
	l.held[h.acct] -= h.amount
	l.available[h.acct] += h.amount
	h.open = false
	return nil
}

// Refund credits funds back to the wallet. Idempotent on ref.
func (l *Ledger) Refund(org, currency string, amount int64, ref string) error {
	if amount <= 0 {
		return ErrNonPositive
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if ref != "" {
		if _, seen := l.refs["refund:"+ref]; seen {
			return nil
		}
		l.refs["refund:"+ref] = "ok"
	}
	l.available[acct{org, currency}] += amount
	return nil
}

// Balance returns derived available and held amounts for an (org,currency).
func (l *Ledger) Balance(org, currency string) (available, held int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	a := acct{org, currency}
	return l.available[a], l.held[a]
}
