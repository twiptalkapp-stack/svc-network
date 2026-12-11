//go:build windows

package ipc

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// PipeName is the local endpoint. It is a named pipe, not TCP, and remote
// clients are rejected by the pipe flag below.
const PipeName = `\\.\pipe\svc-validator-v1`

const (
	fileFlagFirstPipeInstance = 0x00080000
	pipeRejectRemoteClients   = 0x00000008

	// pipeClientAccess asks for data read/write and synchronize without the
	// generic-write mapping, which for a pipe includes
	// FILE_CREATE_PIPE_INSTANCE.
	pipeClientAccess = windows.FILE_READ_DATA | windows.FILE_WRITE_DATA |
		windows.FILE_READ_ATTRIBUTES | windows.SYNCHRONIZE
)

var (
	kernel32           = windows.NewLazySystemDLL("kernel32.dll")
	procWaitNamedPipeW = kernel32.NewProc("WaitNamedPipeW")
)

func waitNamedPipe(name *uint16, timeoutMS uint32) bool {
	r, _, _ := procWaitNamedPipeW.Call(uintptr(unsafe.Pointer(name)), uintptr(timeoutMS))
	runtime.KeepAlive(name)
	return r != 0
}

// basePipeDACL grants full control to SYSTEM and Administrators and explicit
// read/write rights to interactive users. The explicit mask deliberately omits
// FILE_CREATE_PIPE_INSTANCE (0x4) so an interactive user cannot squat the pipe
// name between server instances. The DACL is protected from inherited ACEs.
// Listen adds the current process account with full control so a service
// virtual account can create its own pipe.
const basePipeDACL = "D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;0x12019b;;;IU)"

// pipeDACLFor returns the base DACL plus full control for the current process
// account. That account must be able to create the first pipe instance; the
// interactive-user ACE above intentionally cannot.
func pipeDACLFor(accountSID string) string {
	if accountSID == "" {
		return basePipeDACL
	}
	return "D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GA;;;" + accountSID + ")(A;;0x12019b;;;IU)"
}

func currentUserSID() (string, error) {
	tok, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return "", err
	}
	defer tok.Close()
	user, err := tok.GetTokenUser()
	if err != nil {
		return "", err
	}
	return user.User.Sid.String(), nil
}

// PipeServer accepts one local connection at a time.
type PipeServer struct {
	name    string
	handler Handler
	timeout time.Duration
	dacl    string

	mu      sync.Mutex
	handle  windows.Handle
	closed  bool
	started bool
	done    chan struct{}
	once    sync.Once
}

// Listen validates the endpoint and returns a server. The pipe itself is
// created on Serve so an existing instance fails loudly.
func Listen(name string, h Handler, timeout time.Duration) (*PipeServer, error) {
	if name == "" {
		name = PipeName
	}
	sid, err := currentUserSID()
	if err != nil {
		return nil, fmt.Errorf("ipc: resolve current account SID: %w", err)
	}
	dacl := pipeDACLFor(sid)
	if _, err := windows.SecurityDescriptorFromString(dacl); err != nil {
		return nil, fmt.Errorf("ipc: invalid pipe DACL: %w", err)
	}
	return &PipeServer{name: name, handler: h, timeout: timeout, dacl: dacl, done: make(chan struct{})}, nil
}

func (s *PipeServer) Name() string { return s.name }

func (s *PipeServer) create(first bool) (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(s.name)
	if err != nil {
		return 0, err
	}
	sd, err := windows.SecurityDescriptorFromString(s.dacl)
	if err != nil {
		return 0, err
	}
	sa := windows.SecurityAttributes{
		Length:             uint32(unsafe.Sizeof(windows.SecurityAttributes{})),
		SecurityDescriptor: sd,
	}
	flags := uint32(windows.PIPE_ACCESS_DUPLEX)
	if first {
		flags |= fileFlagFirstPipeInstance
	}
	// PIPE_REJECT_REMOTE_CLIENTS belongs in the pipe-mode argument, not the
	// open-mode argument.
	pipeMode := uint32(windows.PIPE_TYPE_BYTE | windows.PIPE_READMODE_BYTE | windows.PIPE_WAIT | pipeRejectRemoteClients)
	return windows.CreateNamedPipe(
		name,
		flags,
		pipeMode,
		1,
		64<<10,
		64<<10,
		0,
		&sa,
	)
}

// Serve blocks until Close is called.
func (s *PipeServer) Serve() error {
	defer s.once.Do(func() { close(s.done) })
	s.mu.Lock()
	s.started = true
	s.mu.Unlock()
	first := true
	for {
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			return nil
		}
		s.mu.Unlock()

		h, err := s.create(first)
		first = false
		if err != nil {
			s.mu.Lock()
			closed := s.closed
			s.mu.Unlock()
			if closed {
				return nil
			}
			return fmt.Errorf("ipc: create named pipe: %w", err)
		}
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			_ = windows.CloseHandle(h)
			return nil
		}
		s.handle = h
		s.mu.Unlock()

		err = windows.ConnectNamedPipe(h, nil)
		if err != nil && err != windows.ERROR_PIPE_CONNECTED {
			s.mu.Lock()
			closed := s.closed
			s.handle = 0
			s.mu.Unlock()
			_ = windows.CloseHandle(h)
			if closed {
				return nil
			}
			return fmt.Errorf("ipc: connect named pipe: %w", err)
		}

		conn := os.NewFile(uintptr(h), s.name)
		_ = ServeConn(conn, s.handler, s.timeout)
		_ = conn.Close()

		s.mu.Lock()
		s.handle = 0
		closed := s.closed
		s.mu.Unlock()
		if closed {
			return nil
		}
	}
}

// Close unblocks Serve and releases the pipe instance. Closing a handle with a
// pending synchronous ConnectNamedPipe blocks, so wake the accept with a
// throwaway local client and let Serve close its own handle.
func (s *PipeServer) Close() error {
	s.mu.Lock()
	if s.closed {
		started := s.started
		s.mu.Unlock()
		if started {
			<-s.done
		}
		return nil
	}
	s.closed = true
	started := s.started
	h := s.handle
	s.mu.Unlock()
	if !started {
		return nil
	}
	if h != 0 {
		go func() {
			f, err := dial(context.Background(), s.name)
			if err == nil {
				_ = f.Close()
			}
		}()
	}
	select {
	case <-s.done:
	case <-time.After(5 * time.Second):
		if h != 0 {
			return windows.CloseHandle(h)
		}
	}
	return nil
}

// dial opens one pipe client connection.
func dial(ctx context.Context, name string) (*os.File, error) {
	if name == "" {
		name = PipeName
	}
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(
		p,
		pipeClientAccess,
		0,
		nil,
		windows.OPEN_EXISTING,
		0,
		0,
	)
	if err != nil {
		if err == windows.ERROR_PIPE_BUSY {
			if waitNamedPipe(p, 2000) {
				h, err = windows.CreateFile(p, pipeClientAccess, 0, nil, windows.OPEN_EXISTING, 0, 0)
			}
		}
		if err != nil {
			return nil, err
		}
	}
	if ctx.Err() != nil {
		_ = windows.CloseHandle(h)
		return nil, ctx.Err()
	}
	return os.NewFile(uintptr(h), name), nil
}
