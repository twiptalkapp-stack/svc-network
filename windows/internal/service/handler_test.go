package service

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/consent"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/ipc"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/status"
)

func roundTrip(t *testing.T, h *Handler, req protocol.Request) protocol.Response {
	t.Helper()
	server, client := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = ipc.ServeConn(server, h, 3*time.Second)
	}()
	body, err := protocol.EncodeRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	if err := protocol.WriteFrame(client, body); err != nil {
		t.Fatal(err)
	}
	raw, err := protocol.ReadFrame(client)
	if err != nil {
		t.Fatal(err)
	}
	_ = client.Close()
	<-done
	resp, err := protocol.DecodeResponse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func handlerEnv(t *testing.T) *Handler {
	t.Helper()
	env := setupDevnet(t)
	c := newTestController(t, env, nil, nil, "")
	return &Handler{Controller: c, Version: "test"}
}

func TestHandlerHello(t *testing.T) {
	h := handlerEnv(t)
	resp := roundTrip(t, h, protocol.Request{Version: 1, ID: "1", Op: protocol.OpHello})
	if !resp.OK {
		t.Fatalf("hello failed: %+v", resp.Error)
	}
	var result struct {
		ProtocolVersion int             `json:"protocol_version"`
		Capabilities    map[string]bool `json:"capabilities"`
	}
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		t.Fatal(err)
	}
	if result.ProtocolVersion != protocol.Version {
		t.Fatalf("protocol version = %d", result.ProtocolVersion)
	}
	if result.Capabilities["mainnet"] || result.Capabilities["key_management"] || result.Capabilities["vault_unlock"] {
		t.Fatalf("unexpected capabilities: %+v", result.Capabilities)
	}
}

func TestHandlerStatus(t *testing.T) {
	h := handlerEnv(t)
	resp := roundTrip(t, h, protocol.Request{Version: 1, ID: "1", Op: protocol.OpStatus})
	if !resp.OK {
		t.Fatalf("status failed: %+v", resp.Error)
	}
	var s status.Snapshot
	if err := json.Unmarshal(resp.Result, &s); err != nil {
		t.Fatal(err)
	}
	if err := status.Validate(s); err != nil {
		t.Fatal(err)
	}
	if s.Mainnet.Available {
		t.Fatal("mainnet must be unavailable")
	}
}

func TestHandlerRejectsTrailingArgs(t *testing.T) {
	h := handlerEnv(t)
	resp := h.Handle(context.Background(), protocol.Request{
		Version: 1,
		ID:      "1",
		Op:      protocol.OpLogs,
		Args:    json.RawMessage(`{"tail":5}{"tail":6}`),
	})
	if resp.OK || resp.Error == nil || resp.Error.Code != protocol.CodeInvalidRequest {
		t.Fatalf("expected invalid_request, got %+v", resp)
	}
}

func TestHandlerStartStop(t *testing.T) {
	h := handlerEnv(t)
	resp := roundTrip(t, h, protocol.Request{Version: 1, ID: "1", Op: protocol.OpStart})
	if !resp.OK {
		t.Fatalf("start failed: %+v", resp.Error)
	}
	var s status.Snapshot
	if err := json.Unmarshal(resp.Result, &s); err != nil {
		t.Fatal(err)
	}
	if s.Node.State != status.NodeRunning {
		t.Fatalf("node state = %q", s.Node.State)
	}
	resp = roundTrip(t, h, protocol.Request{Version: 1, ID: "2", Op: protocol.OpStop})
	if !resp.OK {
		t.Fatalf("stop failed: %+v", resp.Error)
	}
}

func TestHandlerUnknownOp(t *testing.T) {
	h := handlerEnv(t)
	resp := roundTrip(t, h, protocol.Request{Version: 1, ID: "1", Op: "drop_tables"})
	if resp.OK || resp.Error == nil || resp.Error.Code != protocol.CodeInvalidRequest {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestHandlerRejectsUnknownArgs(t *testing.T) {
	h := handlerEnv(t)
	resp := roundTrip(t, h, protocol.Request{
		Version: 1,
		ID:      "1",
		Op:      protocol.OpLogs,
		Args:    json.RawMessage(`{"tail":10,"surprise":true}`),
	})
	if resp.OK || resp.Error == nil || resp.Error.Code != protocol.CodeInvalidRequest {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestHandlerSettingsRejectsMainnet(t *testing.T) {
	h := handlerEnv(t)
	resp := roundTrip(t, h, protocol.Request{
		Version: 1,
		ID:      "1",
		Op:      protocol.OpSettingsSet,
		Args:    json.RawMessage(`{"profile":"mainnet","devnet_home":""}`),
	})
	if resp.OK || resp.Error == nil || resp.Error.Code != protocol.CodeInvalidRequest {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestHandlerConsent(t *testing.T) {
	h := handlerEnv(t)
	resp := roundTrip(t, h, protocol.Request{Version: 1, ID: "1", Op: protocol.OpConsentGet})
	if !resp.OK {
		t.Fatalf("consent get failed: %+v", resp.Error)
	}
	var got struct {
		Text        string `json:"text"`
		TextVersion string `json:"text_version"`
	}
	if err := json.Unmarshal(resp.Result, &got); err != nil {
		t.Fatal(err)
	}
	if got.Text != consent.Text || got.TextVersion != consent.TextVersion {
		t.Fatalf("unexpected consent text: %+v", got)
	}
	args, _ := json.Marshal(map[string]any{
		"enabled":      true,
		"text_version": got.TextVersion,
		"text":         got.Text,
	})
	resp = roundTrip(t, h, protocol.Request{Version: 1, ID: "2", Op: protocol.OpConsentSet, Args: args})
	if !resp.OK {
		t.Fatalf("consent set failed: %+v", resp.Error)
	}
}

func TestHandlerLogsAndDiagnostics(t *testing.T) {
	h := handlerEnv(t)
	resp := roundTrip(t, h, protocol.Request{Version: 1, ID: "1", Op: protocol.OpLogs, Args: json.RawMessage(`{"tail":10}`)})
	if !resp.OK {
		t.Fatalf("logs failed: %+v", resp.Error)
	}
	var logs LogResult
	if err := json.Unmarshal(resp.Result, &logs); err != nil {
		t.Fatal(err)
	}
	resp = roundTrip(t, h, protocol.Request{Version: 1, ID: "2", Op: protocol.OpDiagnostics})
	if !resp.OK {
		t.Fatalf("diagnostics failed: %+v", resp.Error)
	}
}

func TestHandlerRejectsInvalidFrame(t *testing.T) {
	h := &Handler{Controller: newTestController(t, setupDevnet(t), nil, nil, ""), Version: "test"}
	server, client := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = ipc.ServeConn(server, h, 1*time.Second)
	}()
	if err := protocol.WriteFrame(client, []byte(`{"v":1,"id":"1","op":"status","bogus":1}`)); err != nil {
		t.Fatal(err)
	}
	raw, err := protocol.ReadFrame(client)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := protocol.DecodeResponse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if resp.OK || resp.Error == nil || resp.Error.Code != protocol.CodeInvalidRequest {
		t.Fatalf("unexpected response: %+v", resp)
	}
	_ = client.Close()
	<-done
}
