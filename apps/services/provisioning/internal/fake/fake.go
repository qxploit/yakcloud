// Package fake is an in-test ComputeProvider used by the vertical slice. The real fake
// adapter lives at libs/adapters/compute/fake (its own Nx project); this mirror keeps the
// saga test self-contained.
package fake

import (
	"context"
	"errors"

	commonv1 "github.com/yakcloud/yakcloud/libs/contracts/gen/go/yakcloud/common/v1"
	portsv1 "github.com/yakcloud/yakcloud/libs/contracts/gen/go/yakcloud/ports/v1"
)

// OK always provisions successfully.
type OK struct{}

func (OK) CreateInstance(_ context.Context, spec *portsv1.InstanceSpec) (*portsv1.Instance, error) {
	return &portsv1.Instance{
		Ref:   &commonv1.ResourceRef{Id: "i-123", ExternalRef: "fake-123", Provider: "fake"},
		State: commonv1.LifecycleState_LIFECYCLE_STATE_ACTIVE,
		Spec:  spec,
	}, nil
}

func (OK) DeleteInstance(_ context.Context, _ string) error { return nil }

// Failing always fails to provision (to exercise compensation).
type Failing struct{}

func (Failing) CreateInstance(_ context.Context, _ *portsv1.InstanceSpec) (*portsv1.Instance, error) {
	return nil, errors.New("fake: provider boom")
}

func (Failing) DeleteInstance(_ context.Context, _ string) error { return nil }
