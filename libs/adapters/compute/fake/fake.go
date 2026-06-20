// Package fake is an in-memory ComputeProvider adapter used to validate the architecture
// without a real upstream provider. It implements the generated port handler; as an adapter
// (tag type:adapter) it depends only on the contracts — and the provider name "fake" never
// leaks past this package (P1/P2).
package fake

import (
	"context"
	"fmt"
	"sync"

	"connectrpc.com/connect"

	commonv1 "github.com/yakcloud/yakcloud/libs/contracts/gen/go/yakcloud/common/v1"
	portsv1 "github.com/yakcloud/yakcloud/libs/contracts/gen/go/yakcloud/ports/v1"
	"github.com/yakcloud/yakcloud/libs/contracts/gen/go/yakcloud/ports/v1/portsv1connect"
)

type Adapter struct {
	mu        sync.Mutex
	seq       int
	instances map[string]*portsv1.Instance
}

func New() *Adapter { return &Adapter{instances: map[string]*portsv1.Instance{}} }

// Compile-time proof the adapter satisfies the generated ComputeProvider contract.
var _ portsv1connect.ComputeProviderHandler = (*Adapter)(nil)

func (a *Adapter) Capability(_ context.Context, _ *connect.Request[portsv1.ComputeCapabilityRequest]) (*connect.Response[commonv1.Capability], error) {
	return connect.NewResponse(&commonv1.Capability{
		Port:      "ComputeProvider",
		Provider:  "fake",
		Regions:   []string{"is-rey-1"},
		Residency: []string{"is"},
		Weight:    1,
	}), nil
}

func (a *Adapter) CreateInstance(_ context.Context, req *connect.Request[portsv1.CreateInstanceRequest]) (*connect.Response[portsv1.Instance], error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.seq++
	id := fmt.Sprintf("fake-%d", a.seq)
	inst := &portsv1.Instance{
		Ref:   &commonv1.ResourceRef{Id: id, ExternalRef: id, Provider: "fake"},
		State: commonv1.LifecycleState_LIFECYCLE_STATE_ACTIVE,
		Spec:  req.Msg.GetSpec(),
	}
	a.instances[id] = inst
	return connect.NewResponse(inst), nil
}

func (a *Adapter) GetInstance(_ context.Context, req *connect.Request[portsv1.GetInstanceRequest]) (*connect.Response[portsv1.Instance], error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	inst, ok := a.instances[req.Msg.GetId()]
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("instance %q not found", req.Msg.GetId()))
	}
	return connect.NewResponse(inst), nil
}

func (a *Adapter) DeleteInstance(_ context.Context, req *connect.Request[portsv1.DeleteInstanceRequest]) (*connect.Response[portsv1.DeleteInstanceResponse], error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.instances, req.Msg.GetId())
	return connect.NewResponse(&portsv1.DeleteInstanceResponse{}), nil
}
