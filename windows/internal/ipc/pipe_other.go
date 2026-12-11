//go:build !windows

package ipc

import (
	"context"
	"time"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
)

// PipeName is documented on all platforms; the transport is Windows-only.
const PipeName = `\\.\pipe\svc-validator-v1`

// PipeServer is a stub on non-Windows platforms.
type PipeServer struct{}

func Listen(name string, h Handler, timeout time.Duration) (*PipeServer, error) {
	return nil, ErrUnsupported
}

func (s *PipeServer) Name() string { return "" }
func (s *PipeServer) Serve() error { return ErrUnsupported }
func (s *PipeServer) Close() error { return nil }

func dial(ctx context.Context, name string) (*osFile, error) {
	return nil, ErrUnsupported
}

// osFile is never constructed off Windows; it exists only to keep the shared
// Call signature compiling.
type osFile struct{}

func (f *osFile) Write(p []byte) (int, error) { return 0, ErrUnsupported }
func (f *osFile) Read(p []byte) (int, error)  { return 0, ErrUnsupported }
func (f *osFile) Close() error                { return nil }

var _ = protocol.Version
