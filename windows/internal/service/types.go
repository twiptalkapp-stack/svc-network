// Package service implements the least-privilege background supervisor and the
// request handlers behind the local IPC pipe. It never reads validator keys.
package service

import (
	"context"
	"fmt"
	"io"
)

// OpError is a safe, classified failure returned across IPC.
type OpError struct {
	Code    string
	Message string
}

func (e *OpError) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

func opErr(code, format string, args ...any) *OpError {
	return &OpError{Code: code, Message: fmt.Sprintf(format, args...)}
}

// LaunchSpec describes a child process without a shell. Path and Args are
// passed directly to the operating system.
type LaunchSpec struct {
	Path   string
	Args   []string
	Env    []string
	Dir    string
	Stdout io.Writer
	Stderr io.Writer
}

// CommandResult is the captured result of a short-lived command.
type CommandResult struct {
	ExitCode int
	Stdout   string
	Stderr   string
}

// Process is a supervised child process.
type Process interface {
	PID() int
	Wait() (int, error)
	Kill() error
}

// Runner starts processes. Tests inject a fake; production uses exec.
type Runner interface {
	Start(ctx context.Context, spec LaunchSpec) (Process, error)
	Run(ctx context.Context, spec LaunchSpec) (CommandResult, error)
}

// Runtime is the manager's truthful view of the node.
type Runtime struct {
	State            string
	PID              int
	Managed          bool
	StartedAt        string
	ExitCode         *int
	LogPath          string
	Reason           string
	Restarts         int
	NextRestartAt    string
	ChainID          string
	NetworkID        string
	RPCEndpoint      string
	RPCReachable     bool
	RPCError         string
	Height           *int64
	CatchingUp       *bool
	PeerCount        *int
	LatestBlockTime  *string
	ValidatorAddress *string
}

// LogResult is a bounded, redacted log tail.
type LogResult struct {
	File      string   `json:"file,omitempty"`
	Lines     []string `json:"lines"`
	Truncated bool     `json:"truncated"`
	Error     string   `json:"error,omitempty"`
}

// DiagnosticResult is a redacted diagnostics report.
type DiagnosticResult struct {
	OK       bool   `json:"ok"`
	ExitCode int    `json:"exit_code"`
	Output   string `json:"output"`
	Error    string `json:"error,omitempty"`
}

// Manager owns one node profile.
type Manager interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Runtime(ctx context.Context) Runtime
	Logs(ctx context.Context, tail int) (LogResult, error)
	Diagnostics(ctx context.Context) (DiagnosticResult, error)
	Close(ctx context.Context)
}
