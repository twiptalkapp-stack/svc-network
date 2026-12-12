//go:build !windows

package ipc

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
)

func TestCallUnsupportedOutsideWindows(t *testing.T) {
	_, err := Call(context.Background(), PipeName, protocol.Request{Version: 1, ID: "1", Op: protocol.OpHello}, time.Second)
	if !errors.Is(err, ErrUnsupported) {
		t.Fatalf("expected ErrUnsupported, got %v", err)
	}
}
