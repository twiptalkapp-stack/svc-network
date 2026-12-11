package ipc

import (
	"context"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
)

type testHandler struct {
	sleep time.Duration
}

func (h testHandler) Handle(ctx context.Context, req protocol.Request) protocol.Response {
	if h.sleep > 0 {
		select {
		case <-time.After(h.sleep):
		case <-ctx.Done():
			return protocol.Fail(req.ID, protocol.CodeTimeout, "handler cancelled")
		}
	}
	return protocol.OKResult(req.ID, map[string]string{"op": req.Op})
}

func TestServeConnRoundTrip(t *testing.T) {
	server, client := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = ServeConn(server, testHandler{}, time.Second)
	}()
	body, err := protocol.EncodeRequest(protocol.Request{Version: 1, ID: "1", Op: protocol.OpHello})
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
	resp, err := protocol.DecodeResponse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !resp.OK || resp.ID != "1" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	_ = client.Close()
	<-done
}

func TestServeConnRejectsOversize(t *testing.T) {
	server, client := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := ServeConn(server, testHandler{}, time.Second); err == nil {
			t.Error("expected oversize frame to fail")
		}
	}()
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], protocol.MaxMessageBytes+1)
	if _, err := client.Write(header[:]); err != nil {
		t.Fatal(err)
	}
	_ = client.Close()
	<-done
}

func TestServeConnTimeout(t *testing.T) {
	server, client := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = ServeConn(server, testHandler{sleep: 500 * time.Millisecond}, 50*time.Millisecond)
	}()
	body, _ := protocol.EncodeRequest(protocol.Request{Version: 1, ID: "1", Op: protocol.OpHello})
	if err := protocol.WriteFrame(client, body); err != nil {
		t.Fatal(err)
	}
	if raw, err := protocol.ReadFrame(client); err == nil {
		resp, derr := protocol.DecodeResponse(raw)
		if derr != nil {
			t.Fatalf("timeout response did not decode: %v", derr)
		}
		if resp.Error == nil || resp.Error.Code != protocol.CodeTimeout {
			t.Fatalf("expected a timeout response or a closed connection, got %+v", resp)
		}
	}
	_ = client.Close()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("ServeConn did not return after timeout")
	}
}

func TestServeConnInvalidRequest(t *testing.T) {
	server, client := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = ServeConn(server, testHandler{}, time.Second)
	}()
	if err := protocol.WriteFrame(client, []byte(`{"v":1,"id":"1","op":"status","bogus":true}`)); err != nil {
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
