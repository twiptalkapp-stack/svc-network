//go:build windows

package winapp

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/ipc"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
)

// Options configures the dashboard window.
type Options struct {
	PipeName string
	Version  string
}

type client interface {
	call(op string, args any) (protocol.Response, error)
}

type ipcClient struct{ name string }

func (c ipcClient) call(op string, args any) (protocol.Response, error) {
	var raw json.RawMessage
	if args != nil {
		b, err := json.Marshal(args)
		if err != nil {
			return protocol.Response{}, err
		}
		raw = b
	}
	req := protocol.Request{
		Version: protocol.Version,
		ID:      fmt.Sprintf("%d", time.Now().UnixNano()),
		Op:      op,
		Args:    raw,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	return ipc.Call(ctx, c.name, req, 30*time.Second)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n... (truncated)"
}
