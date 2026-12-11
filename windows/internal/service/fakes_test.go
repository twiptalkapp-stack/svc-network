package service

import (
	"context"
	"sync"
	"time"
)

type fakeProcess struct {
	pid      int
	killCh   chan struct{}
	once     sync.Once
	exitCode int
	exitErr  error
}

func newFakeProcess(pid int) *fakeProcess {
	return &fakeProcess{pid: pid, killCh: make(chan struct{})}
}

func (p *fakeProcess) PID() int { return p.pid }

func (p *fakeProcess) Wait() (int, error) {
	<-p.killCh
	return p.exitCode, p.exitErr
}

func (p *fakeProcess) Kill() error {
	p.once.Do(func() { close(p.killCh) })
	return nil
}

type fakeRunner struct {
	mu       sync.Mutex
	started  []LaunchSpec
	startErr error
	proc     Process
	runFn    func(ctx context.Context, spec LaunchSpec) (CommandResult, error)
}

func (r *fakeRunner) Start(ctx context.Context, spec LaunchSpec) (Process, error) {
	r.mu.Lock()
	r.started = append(r.started, spec)
	r.mu.Unlock()
	if r.startErr != nil {
		return nil, r.startErr
	}
	if r.proc != nil {
		return r.proc, nil
	}
	return newFakeProcess(1234), nil
}

func (r *fakeRunner) Run(ctx context.Context, spec LaunchSpec) (CommandResult, error) {
	r.mu.Lock()
	r.started = append(r.started, spec)
	r.mu.Unlock()
	if r.runFn != nil {
		return r.runFn(ctx, spec)
	}
	return CommandResult{}, nil
}

func (r *fakeRunner) startedSpecs() []LaunchSpec {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]LaunchSpec, len(r.started))
	copy(out, r.started)
	return out
}

type fakeRPC struct {
	data  ChainData
	err   error
	calls int
	mu    sync.Mutex
}

func (r *fakeRPC) Status(ctx context.Context, endpoint string) (ChainData, error) {
	r.mu.Lock()
	r.calls++
	r.mu.Unlock()
	return r.data, r.err
}

func ptrInt64(v int64) *int64    { return &v }
func ptrBool(v bool) *bool       { return &v }
func ptrInt(v int) *int          { return &v }
func ptrString(v string) *string { return &v }

func fixedClock() time.Time {
	return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
}
