package fake

import (
	"context"
	"testing"

	"connectrpc.com/connect"

	commonv1 "github.com/yakcloud/yakcloud/libs/contracts/gen/go/yakcloud/common/v1"
	portsv1 "github.com/yakcloud/yakcloud/libs/contracts/gen/go/yakcloud/ports/v1"
)

func TestFakeComputeLifecycle(t *testing.T) {
	a := New()
	ctx := context.Background()

	created, err := a.CreateInstance(ctx, connect.NewRequest(&portsv1.CreateInstanceRequest{
		Spec: &portsv1.InstanceSpec{Region: "is-rey-1", Size: "s-1", Image: "ubuntu-24.04"},
	}))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := created.Msg.GetRef().GetId()
	if created.Msg.GetState() != commonv1.LifecycleState_LIFECYCLE_STATE_ACTIVE {
		t.Fatalf("state = %v, want ACTIVE", created.Msg.GetState())
	}
	if created.Msg.GetRef().GetProvider() != "fake" {
		t.Fatalf("provider = %q, want fake", created.Msg.GetRef().GetProvider())
	}

	if _, err := a.GetInstance(ctx, connect.NewRequest(&portsv1.GetInstanceRequest{Id: id})); err != nil {
		t.Fatalf("get: %v", err)
	}
	if _, err := a.DeleteInstance(ctx, connect.NewRequest(&portsv1.DeleteInstanceRequest{Id: id})); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := a.GetInstance(ctx, connect.NewRequest(&portsv1.GetInstanceRequest{Id: id})); err == nil {
		t.Fatal("expected not-found after delete")
	}
}

func TestFakeCapability(t *testing.T) {
	a := New()
	resp, err := a.Capability(context.Background(), connect.NewRequest(&portsv1.ComputeCapabilityRequest{}))
	if err != nil {
		t.Fatalf("capability: %v", err)
	}
	if resp.Msg.GetProvider() != "fake" || resp.Msg.GetPort() != "ComputeProvider" {
		t.Fatalf("capability = %s/%s", resp.Msg.GetPort(), resp.Msg.GetProvider())
	}
}
