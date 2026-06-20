// Package saga implements the provisioning money+resource saga (ADR-0007 / billing chapter):
//
//	price -> wallet.Hold -> provider.CreateInstance (via port)
//	   success -> wallet.Capture -> ACTIVE
//	   failure -> compensate: wallet.Release (+ delete partial resource)
//
// It depends only on the ComputeProvider port and the wallet — never on a provider.
package saga

import (
	"context"
	"fmt"

	"github.com/yakcloud/yakcloud/apps/services/provisioning/internal/ports"
	"github.com/yakcloud/yakcloud/apps/services/provisioning/internal/wallet"
	portsv1 "github.com/yakcloud/yakcloud/libs/contracts/gen/go/yakcloud/ports/v1"
)

// ProvisionInstance runs the happy path with compensation on failure.
func ProvisionInstance(
	ctx context.Context,
	w *wallet.Wallet,
	cp ports.ComputeProvider,
	org string,
	price int64,
	spec *portsv1.InstanceSpec,
) (*portsv1.Instance, error) {
	holdID, err := w.Hold(org, price)
	if err != nil {
		return nil, fmt.Errorf("hold: %w", err)
	}

	inst, err := cp.CreateInstance(ctx, spec)
	if err != nil {
		// compensate: return the held funds; a partial resource (if any) would be deleted here.
		_ = w.Release(holdID)
		return nil, fmt.Errorf("provision failed, compensated: %w", err)
	}

	if err := w.Capture(holdID); err != nil {
		return nil, fmt.Errorf("capture: %w", err)
	}
	return inst, nil
}
