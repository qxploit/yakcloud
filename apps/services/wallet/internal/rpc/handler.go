// Package rpc adapts the WalletService Connect interface (generated from contracts) to the
// in-process ledger core. This is the inbound adapter in the hexagon; the ledger is the domain.
package rpc

import (
	"context"

	"connectrpc.com/connect"

	"github.com/yakcloud/yakcloud/apps/services/wallet/internal/ledger"
	commonv1 "github.com/yakcloud/yakcloud/libs/contracts/gen/go/yakcloud/common/v1"
	servicesv1 "github.com/yakcloud/yakcloud/libs/contracts/gen/go/yakcloud/services/v1"
	"github.com/yakcloud/yakcloud/libs/contracts/gen/go/yakcloud/services/v1/servicesv1connect"
)

const defaultCurrency = "USD"

type Handler struct{ l *ledger.Ledger }

func New(l *ledger.Ledger) *Handler { return &Handler{l: l} }

// Compile-time proof this satisfies the generated WalletService contract.
var _ servicesv1connect.WalletServiceHandler = (*Handler)(nil)

func mapErr(err error) error {
	switch err {
	case nil:
		return nil
	case ledger.ErrInsufficientFunds, ledger.ErrHoldNotOpen:
		return connect.NewError(connect.CodeFailedPrecondition, err)
	default:
		return connect.NewError(connect.CodeInvalidArgument, err)
	}
}

func ack(token string) *connect.Response[servicesv1.WalletMutationAck] {
	return connect.NewResponse(&servicesv1.WalletMutationAck{EntryId: token})
}

func (h *Handler) Credit(_ context.Context, req *connect.Request[servicesv1.CreditRequest]) (*connect.Response[servicesv1.WalletMutationAck], error) {
	m := req.Msg
	if err := h.l.Credit(m.GetOrgId(), m.GetAmount().GetCurrency(), m.GetAmount().GetMinorUnits(), m.GetReference()); err != nil {
		return nil, mapErr(err)
	}
	return ack(m.GetReference()), nil
}

func (h *Handler) Hold(_ context.Context, req *connect.Request[servicesv1.HoldRequest]) (*connect.Response[servicesv1.HoldResponse], error) {
	m := req.Msg
	id, err := h.l.Hold(m.GetOrgId(), m.GetAmount().GetCurrency(), m.GetAmount().GetMinorUnits(), m.GetReference())
	if err != nil {
		return nil, mapErr(err)
	}
	return connect.NewResponse(&servicesv1.HoldResponse{HoldId: id}), nil
}

func (h *Handler) Capture(_ context.Context, req *connect.Request[servicesv1.CaptureRequest]) (*connect.Response[servicesv1.WalletMutationAck], error) {
	if err := h.l.Capture(req.Msg.GetHoldId()); err != nil {
		return nil, mapErr(err)
	}
	return ack(req.Msg.GetHoldId()), nil
}

func (h *Handler) Release(_ context.Context, req *connect.Request[servicesv1.ReleaseRequest]) (*connect.Response[servicesv1.WalletMutationAck], error) {
	if err := h.l.Release(req.Msg.GetHoldId()); err != nil {
		return nil, mapErr(err)
	}
	return ack(req.Msg.GetHoldId()), nil
}

func (h *Handler) Refund(_ context.Context, req *connect.Request[servicesv1.RefundRequest]) (*connect.Response[servicesv1.WalletMutationAck], error) {
	m := req.Msg
	org := m.GetCtx().GetTenant().GetOrgId()
	if err := h.l.Refund(org, m.GetAmount().GetCurrency(), m.GetAmount().GetMinorUnits(), m.GetReference()); err != nil {
		return nil, mapErr(err)
	}
	return ack(m.GetReference()), nil
}

func (h *Handler) GetBalance(_ context.Context, req *connect.Request[servicesv1.GetBalanceRequest]) (*connect.Response[servicesv1.Balance], error) {
	available, held := h.l.Balance(req.Msg.GetOrgId(), defaultCurrency)
	return connect.NewResponse(&servicesv1.Balance{
		Available: &commonv1.Money{MinorUnits: available, Currency: defaultCurrency},
		Held:      &commonv1.Money{MinorUnits: held, Currency: defaultCurrency},
	}), nil
}
