// Package ipc carries one length-prefixed request per connection. The Windows
// transport is a named pipe with an explicit DACL; tests use net.Pipe.
package ipc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
)

// ErrUnsupported is returned on platforms without the Windows pipe transport.
var ErrUnsupported = errors.New("ipc: named pipes are only available on Windows")

// DefaultTimeout bounds one request end-to-end, including handler work.
const DefaultTimeout = 30 * time.Second

// Handler processes one request.
type Handler interface {
	Handle(ctx context.Context, req protocol.Request) protocol.Response
}

// ServeConn handles exactly one request on conn and writes one response.
// The connection is bounded by timeout; on expiry it is closed to unblock a
// stalled read or write.
func ServeConn(conn io.ReadWriteCloser, h Handler, timeout time.Duration) error {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	timer := time.AfterFunc(timeout, func() {
		cancel()
		_ = conn.Close()
	})
	defer timer.Stop()

	body, err := protocol.ReadFrame(conn)
	if err != nil {
		return err
	}
	req, err := protocol.DecodeRequest(body)
	if err != nil {
		writeResponse(conn, protocol.Fail("", protocol.CodeInvalidRequest, err.Error()))
		return err
	}
	resp := h.Handle(ctx, req)
	if resp.ID != req.ID {
		resp.ID = req.ID
	}
	return writeResponse(conn, resp)
}

func writeResponse(w io.Writer, resp protocol.Response) error {
	body, err := protocol.EncodeResponse(resp)
	if err != nil {
		fallback, _ := protocol.EncodeResponse(protocol.Fail(resp.ID, protocol.CodeInternal, "response encoding failed"))
		if fallback == nil {
			return err
		}
		body = fallback
	}
	return protocol.WriteFrame(w, body)
}

// Call sends one request and reads one response. The caller must create a new
// client for each call; this keeps the service's single-instance pipe simple.
func Call(ctx context.Context, name string, req protocol.Request, timeout time.Duration) (protocol.Response, error) {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	body, err := protocol.EncodeRequest(req)
	if err != nil {
		return protocol.Response{}, err
	}
	conn, err := dial(ctx, name)
	if err != nil {
		return protocol.Response{}, err
	}
	defer conn.Close()

	done := make(chan struct{})
	timer := time.AfterFunc(timeout, func() {
		_ = conn.Close()
		close(done)
	})
	defer timer.Stop()

	if err := protocol.WriteFrame(conn, body); err != nil {
		return protocol.Response{}, err
	}
	raw, err := protocol.ReadFrame(conn)
	if err != nil {
		select {
		case <-done:
			return protocol.Response{}, context.DeadlineExceeded
		default:
		}
		if ctx.Err() != nil {
			return protocol.Response{}, ctx.Err()
		}
		return protocol.Response{}, err
	}
	resp, err := protocol.DecodeResponse(raw)
	if err != nil {
		return protocol.Response{}, err
	}
	if resp.ID != req.ID {
		return protocol.Response{}, fmt.Errorf("ipc: response id %q does not match request id %q", resp.ID, req.ID)
	}
	return resp, nil
}
