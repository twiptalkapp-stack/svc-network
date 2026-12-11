package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/consent"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/status"
)

// Handler dispatches one IPC request. It is the only entry point the pipe
// transport uses.
type Handler struct {
	Controller *Controller
	Version    string
}

// Handle implements the ipc.Handler contract.
func (h *Handler) Handle(ctx context.Context, req protocol.Request) (resp protocol.Response) {
	defer func() {
		if r := recover(); r != nil {
			resp = protocol.Fail(req.ID, protocol.CodeInternal, "internal handler panic")
		}
	}()
	switch req.Op {
	case protocol.OpHello:
		return protocol.OKResult(req.ID, map[string]any{
			"service":          "SvcValidator",
			"service_version":  h.Version,
			"protocol_version": protocol.Version,
			"status_schema":    status.SchemaV1,
			"capabilities": map[string]bool{
				"mainnet":            false,
				"key_management":     false,
				"vault_unlock":       false,
				"auto_start_apply":   false,
				"genesis_generation": false,
				"devnet_provision":   true,
			},
		})
	case protocol.OpStatus:
		s := h.Controller.Snapshot(ctx)
		raw, err := status.Marshal(s)
		if err != nil {
			return protocol.Fail(req.ID, protocol.CodeInternal, "status validation failed")
		}
		if status.ContainsSecretMarker(raw) {
			return protocol.Fail(req.ID, protocol.CodeInternal, "status contained a secret marker and was blocked")
		}
		return protocol.Response{Version: protocol.Version, ID: req.ID, OK: true, Result: raw}
	case protocol.OpStart:
		if err := h.Controller.Start(ctx); err != nil {
			return failFromError(req.ID, err)
		}
		return h.statusResult(req.ID, ctx)
	case protocol.OpStop:
		if err := h.Controller.Stop(ctx); err != nil {
			return failFromError(req.ID, err)
		}
		return h.statusResult(req.ID, ctx)
	case protocol.OpLogs:
		var args struct {
			Tail int `json:"tail"`
		}
		if err := decodeArgs(req.Args, &args); err != nil {
			return protocol.Fail(req.ID, protocol.CodeInvalidRequest, err.Error())
		}
		if args.Tail <= 0 {
			args.Tail = 200
		}
		if args.Tail > 1000 {
			args.Tail = 1000
		}
		res, err := h.Controller.Logs(ctx, args.Tail)
		if err != nil {
			return failFromError(req.ID, err)
		}
		return protocol.OKResult(req.ID, res)
	case protocol.OpDiagnostics:
		res, err := h.Controller.Diagnostics(ctx)
		if err != nil {
			return failFromError(req.ID, err)
		}
		return protocol.OKResult(req.ID, res)
	case protocol.OpSettingsGet:
		return protocol.OKResult(req.ID, h.Controller.Settings())
	case protocol.OpSettingsSet:
		var args struct {
			Profile    string `json:"profile"`
			DevnetHome string `json:"devnet_home"`
		}
		if err := decodeArgs(req.Args, &args); err != nil {
			return protocol.Fail(req.ID, protocol.CodeInvalidRequest, err.Error())
		}
		view, err := h.Controller.SetSelection(ctx, args.Profile, args.DevnetHome)
		if err != nil {
			return failFromError(req.ID, err)
		}
		return protocol.OKResult(req.ID, view)
	case protocol.OpConsentGet:
		rec, err := h.Controller.Consent()
		if err != nil {
			return protocol.Fail(req.ID, protocol.CodeInternal, "consent record is unreadable")
		}
		return protocol.OKResult(req.ID, map[string]any{
			"record":       rec,
			"text_version": consent.TextVersion,
			"text":         consent.Text,
		})
	case protocol.OpConsentSet:
		var args struct {
			Enabled     bool   `json:"enabled"`
			TextVersion string `json:"text_version"`
			Text        string `json:"text"`
		}
		if err := decodeArgs(req.Args, &args); err != nil {
			return protocol.Fail(req.ID, protocol.CodeInvalidRequest, err.Error())
		}
		rec, err := h.Controller.SetConsent(args.Enabled, args.TextVersion, args.Text)
		if err != nil {
			return protocol.Fail(req.ID, protocol.CodeInvalidRequest, err.Error())
		}
		return protocol.OKResult(req.ID, map[string]any{
			"record":       rec,
			"text_version": consent.TextVersion,
		})
	case protocol.OpProvision:
		var args struct {
			ChainID string `json:"chain_id"`
			Moniker string `json:"moniker"`
		}
		if err := decodeArgs(req.Args, &args); err != nil {
			return protocol.Fail(req.ID, protocol.CodeInvalidRequest, err.Error())
		}
		summary, err := h.Controller.ProvisionDevnet(ctx, args.ChainID, args.Moniker)
		if err != nil {
			return failFromError(req.ID, err)
		}
		return protocol.OKResult(req.ID, summary)

	default:
		return protocol.Fail(req.ID, protocol.CodeInvalidRequest, fmt.Sprintf("unknown operation %q", req.Op))
	}
}

func (h *Handler) statusResult(id string, ctx context.Context) protocol.Response {
	s := h.Controller.Snapshot(ctx)
	raw, err := status.Marshal(s)
	if err != nil {
		return protocol.Fail(id, protocol.CodeInternal, "status validation failed")
	}
	if status.ContainsSecretMarker(raw) {
		return protocol.Fail(id, protocol.CodeInternal, "status contained a secret marker and was blocked")
	}
	return protocol.Response{Version: protocol.Version, ID: id, OK: true, Result: raw}
}

func failFromError(id string, err error) protocol.Response {
	var oe *OpError
	if errors.As(err, &oe) {
		return protocol.Fail(id, oe.Code, oe.Message)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return protocol.Fail(id, protocol.CodeTimeout, "request timed out")
	}
	if errors.Is(err, context.Canceled) {
		return protocol.Fail(id, protocol.CodeTimeout, "request cancelled")
	}
	return protocol.Fail(id, protocol.CodeInternal, err.Error())
}

func decodeArgs(raw json.RawMessage, out any) error {
	if len(raw) == 0 {
		return nil
	}
	dec := json.NewDecoder(newSliceReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return fmt.Errorf("invalid arguments: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return errors.New("invalid arguments: trailing data")
	}
	return nil
}
