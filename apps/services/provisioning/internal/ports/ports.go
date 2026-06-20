// Package ports defines the capability-port interfaces the provisioning saga depends on.
// It speaks only the canonical contract types (libs/contracts gen) — never a provider.
package ports

import (
	"context"

	portsv1 "github.com/yakcloud/yakcloud/libs/contracts/gen/go/yakcloud/ports/v1"
)

// ComputeProvider is the port every compute adapter (hetzner, fake, …) implements.
type ComputeProvider interface {
	CreateInstance(ctx context.Context, spec *portsv1.InstanceSpec) (*portsv1.Instance, error)
	DeleteInstance(ctx context.Context, id string) error
}
