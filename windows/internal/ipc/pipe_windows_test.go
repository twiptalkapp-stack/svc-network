//go:build windows

package ipc

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
	"golang.org/x/sys/windows"
)

type echoHandler struct{}

func (echoHandler) Handle(ctx context.Context, req protocol.Request) protocol.Response {
	return protocol.OKResult(req.ID, map[string]string{"op": req.Op})
}

func TestPipeRoundTrip(t *testing.T) {
	name := fmt.Sprintf(`\\.\pipe\svc-validator-test-%d-%d`, os.Getpid(), time.Now().UnixNano())
	srv, err := Listen(name, echoHandler{}, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve() }()
	defer srv.Close()

	var resp protocol.Response
	deadline := time.Now().Add(3 * time.Second)
	for {
		select {
		case err := <-serveErr:
			t.Fatalf("pipe server failed: %v", err)
		default:
		}
		resp, err = Call(context.Background(), name, protocol.Request{Version: 1, ID: "1", Op: protocol.OpHello}, 2*time.Second)
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("pipe did not become ready: %v", err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !resp.OK {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestPipeServerCanCreateInstance(t *testing.T) {
	name := fmt.Sprintf(`\\.\pipe\svc-validator-create-%d-%d`, os.Getpid(), time.Now().UnixNano())
	srv, err := Listen(name, echoHandler{}, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	h, err := srv.create(true)
	if err != nil {
		t.Fatalf("CreateNamedPipe failed: %v", err)
	}
	_ = windows.CloseHandle(h)
}

func TestPipeDACLIsRestricted(t *testing.T) {
	dacl := pipeDACLFor("S-1-5-80-1-2-3-4-5")
	for _, forbidden := range []string{"WD", "AU", "S-1-1-0", "S-1-5-11"} {
		if strings.Contains(dacl, forbidden) {
			t.Fatalf("pipe DACL grants broad access (%s): %s", forbidden, dacl)
		}
	}
	for _, required := range []string{"SY", "BA", "IU", "S-1-5-80-1-2-3-4-5"} {
		if !strings.Contains(dacl, required) {
			t.Fatalf("pipe DACL missing %s: %s", required, dacl)
		}
	}
	if strings.Contains(dacl, "GRGW") || strings.Contains(dacl, "GW") {
		t.Fatalf("interactive users must not receive generic write: %s", dacl)
	}
	if !strings.Contains(dacl, "0x12019b") {
		t.Fatalf("pipe DACL must use the explicit read/write mask: %s", dacl)
	}
}
