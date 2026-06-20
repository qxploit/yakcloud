package saga

import (
	"context"
	"testing"

	"github.com/yakcloud/yakcloud/apps/services/provisioning/internal/fake"
	"github.com/yakcloud/yakcloud/apps/services/provisioning/internal/wallet"
	commonv1 "github.com/yakcloud/yakcloud/libs/contracts/gen/go/yakcloud/common/v1"
	portsv1 "github.com/yakcloud/yakcloud/libs/contracts/gen/go/yakcloud/ports/v1"
)

// The vertical slice: order -> wallet hold -> compute adapter -> capture, and compensation.
func TestProvisionInstance_HappyPath(t *testing.T) {
	w := wallet.New()
	w.Credit("org1", 1000)
	spec := &portsv1.InstanceSpec{Region: "is-rey-1", Size: "s-1", Image: "ubuntu-24.04"}

	inst, err := ProvisionInstance(context.Background(), w, fake.OK{}, "org1", 200, spec)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if inst.GetRef().GetId() != "i-123" {
		t.Fatalf("instance ref = %q, want i-123", inst.GetRef().GetId())
	}
	if inst.GetState() != commonv1.LifecycleState_LIFECYCLE_STATE_ACTIVE {
		t.Fatalf("state = %v, want ACTIVE", inst.GetState())
	}
	if got := w.Available("org1"); got != 800 {
		t.Fatalf("available = %d, want 800 (200 captured)", got)
	}
	if got := w.Held("org1"); got != 0 {
		t.Fatalf("held = %d, want 0 (hold captured)", got)
	}
}

func TestProvisionInstance_CompensatesOnFailure(t *testing.T) {
	w := wallet.New()
	w.Credit("org1", 1000)

	_, err := ProvisionInstance(context.Background(), w, fake.Failing{}, "org1", 200, &portsv1.InstanceSpec{})
	if err == nil {
		t.Fatal("expected provisioning to fail")
	}
	if got := w.Available("org1"); got != 1000 {
		t.Fatalf("available = %d, want 1000 (hold released on compensation)", got)
	}
	if got := w.Held("org1"); got != 0 {
		t.Fatalf("held = %d, want 0", got)
	}
}

func TestProvisionInstance_InsufficientFunds(t *testing.T) {
	w := wallet.New()
	w.Credit("org1", 100)
	_, err := ProvisionInstance(context.Background(), w, fake.OK{}, "org1", 200, &portsv1.InstanceSpec{})
	if err == nil {
		t.Fatal("expected insufficient-funds error")
	}
	if got := w.Available("org1"); got != 100 {
		t.Fatalf("available = %d, want 100 (no hold taken)", got)
	}
}
