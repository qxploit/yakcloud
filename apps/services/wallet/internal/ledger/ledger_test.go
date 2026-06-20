package ledger

import "testing"

func TestCreditIsIdempotent(t *testing.T) {
	l := New()
	_ = l.Credit("org1", "USD", 1000, "r1")
	_ = l.Credit("org1", "USD", 1000, "r1") // same ref -> no double credit
	if a, _ := l.Balance("org1", "USD"); a != 1000 {
		t.Fatalf("available = %d, want 1000 (credit idempotent on ref)", a)
	}
}

func TestHoldCapture(t *testing.T) {
	l := New()
	_ = l.Credit("org1", "USD", 1000, "")
	id, err := l.Hold("org1", "USD", 200, "h1")
	if err != nil {
		t.Fatalf("hold: %v", err)
	}
	if a, h := l.Balance("org1", "USD"); a != 800 || h != 200 {
		t.Fatalf("after hold = %d/%d, want 800/200", a, h)
	}
	if id2, _ := l.Hold("org1", "USD", 200, "h1"); id2 != id {
		t.Fatalf("hold not idempotent: %q vs %q", id, id2)
	}
	if err := l.Capture(id); err != nil {
		t.Fatalf("capture: %v", err)
	}
	if a, h := l.Balance("org1", "USD"); a != 800 || h != 0 {
		t.Fatalf("after capture = %d/%d, want 800/0", a, h)
	}
}

func TestHoldRelease(t *testing.T) {
	l := New()
	_ = l.Credit("org1", "USD", 1000, "")
	id, _ := l.Hold("org1", "USD", 300, "")
	if err := l.Release(id); err != nil {
		t.Fatalf("release: %v", err)
	}
	if a, h := l.Balance("org1", "USD"); a != 1000 || h != 0 {
		t.Fatalf("after release = %d/%d, want 1000/0", a, h)
	}
}

func TestInsufficientFunds(t *testing.T) {
	l := New()
	_ = l.Credit("org1", "USD", 100, "")
	if _, err := l.Hold("org1", "USD", 200, ""); err != ErrInsufficientFunds {
		t.Fatalf("err = %v, want ErrInsufficientFunds", err)
	}
}

func TestRefundIsIdempotent(t *testing.T) {
	l := New()
	_ = l.Credit("org1", "USD", 100, "")
	_ = l.Refund("org1", "USD", 50, "rf1")
	_ = l.Refund("org1", "USD", 50, "rf1") // same ref -> no double refund
	if a, _ := l.Balance("org1", "USD"); a != 150 {
		t.Fatalf("available = %d, want 150", a)
	}
}
