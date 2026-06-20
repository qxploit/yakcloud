// Package wallet is a minimal in-memory custodial ledger for the vertical slice:
// available/held balances with Hold -> (Capture | Release). Real wallet is its own
// Go service with a Postgres double-entry journal; this proves the saga's money flow.
package wallet

import (
	"errors"
	"fmt"
	"sync"
)

var ErrInsufficientFunds = errors.New("wallet: insufficient funds")

type holdRec struct {
	org    string
	amount int64
	closed bool
}

type Wallet struct {
	mu        sync.Mutex
	available map[string]int64
	held      map[string]int64
	holds     map[string]holdRec
	seq       int
}

func New() *Wallet {
	return &Wallet{available: map[string]int64{}, held: map[string]int64{}, holds: map[string]holdRec{}}
}

func (w *Wallet) Credit(org string, amount int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.available[org] += amount
}

func (w *Wallet) Available(org string) int64 { w.mu.Lock(); defer w.mu.Unlock(); return w.available[org] }
func (w *Wallet) Held(org string) int64      { w.mu.Lock(); defer w.mu.Unlock(); return w.held[org] }

// Hold reserves funds (available -> held), returning a hold id. Idempotency would key on
// a reference in the real service; omitted here for brevity.
func (w *Wallet) Hold(org string, amount int64) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.available[org] < amount {
		return "", ErrInsufficientFunds
	}
	w.available[org] -= amount
	w.held[org] += amount
	w.seq++
	id := fmt.Sprintf("hold-%d", w.seq)
	w.holds[id] = holdRec{org: org, amount: amount}
	return id, nil
}

// Capture consumes a hold (held -> spent). Terminal.
func (w *Wallet) Capture(id string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	h, ok := w.holds[id]
	if !ok || h.closed {
		return fmt.Errorf("wallet: hold %q not open", id)
	}
	w.held[h.org] -= h.amount
	h.closed = true
	w.holds[id] = h
	return nil
}

// Release returns a hold to available (compensation). Terminal.
func (w *Wallet) Release(id string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	h, ok := w.holds[id]
	if !ok || h.closed {
		return fmt.Errorf("wallet: hold %q not open", id)
	}
	w.held[h.org] -= h.amount
	w.available[h.org] += h.amount
	h.closed = true
	w.holds[id] = h
	return nil
}
