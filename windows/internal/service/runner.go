package service

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
)

const maxCapturedOutput = 1 << 20

// ExecRunner is the production runner. It never invokes a shell.
type ExecRunner struct{}

// sensitiveEnv lists variables that must never be inherited by a child
// process. The service does not need them and must not leak them.
var sensitiveEnv = map[string]bool{
	"SVC_VALIDATOR_KEY_PASSPHRASE": true,
	"SVC_KEY_PASSPHRASE":           true,
	"SVC_VAULT_PASSPHRASE":         true,
	"SVC_MAINNET_ACK":              true,
}

func cleanEnv(extra []string) []string {
	base := os.Environ()
	out := make([]string, 0, len(base)+len(extra))
	for _, kv := range base {
		name := kv
		if i := strings.IndexByte(kv, '='); i >= 0 {
			name = kv[:i]
		}
		if sensitiveEnv[name] {
			continue
		}
		out = append(out, kv)
	}
	return append(out, extra...)
}

func (ExecRunner) Start(ctx context.Context, spec LaunchSpec) (Process, error) {
	if spec.Path == "" {
		return nil, errors.New("empty executable path")
	}
	cmd := exec.Command(spec.Path, spec.Args...)
	cmd.Env = cleanEnv(spec.Env)
	cmd.Dir = spec.Dir
	cmd.Stdout = spec.Stdout
	cmd.Stderr = spec.Stderr
	configureProcess(cmd)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &execProcess{cmd: cmd}, nil
}

func (ExecRunner) Run(ctx context.Context, spec LaunchSpec) (CommandResult, error) {
	if spec.Path == "" {
		return CommandResult{}, errors.New("empty executable path")
	}
	cmd := exec.CommandContext(ctx, spec.Path, spec.Args...)
	cmd.Env = cleanEnv(spec.Env)
	cmd.Dir = spec.Dir
	var stdout, stderr limitedBuffer
	stdout.limit = maxCapturedOutput
	stderr.limit = maxCapturedOutput
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	configureProcess(cmd)
	err := cmd.Run()
	res := CommandResult{ExitCode: 0, Stdout: stdout.String(), Stderr: stderr.String()}
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			res.ExitCode = ee.ExitCode()
			return res, nil
		}
		if ctx.Err() != nil {
			return res, ctx.Err()
		}
		return res, err
	}
	return res, nil
}

type execProcess struct {
	cmd  *exec.Cmd
	once sync.Once
	code int
	err  error
}

func (p *execProcess) PID() int {
	if p.cmd.Process == nil {
		return 0
	}
	return p.cmd.Process.Pid
}

func (p *execProcess) Wait() (int, error) {
	p.once.Do(func() {
		p.err = p.cmd.Wait()
		p.code = 0
		if p.cmd.ProcessState != nil {
			p.code = p.cmd.ProcessState.ExitCode()
		}
	})
	return p.code, p.err
}

func (p *execProcess) Kill() error {
	if p.cmd.Process == nil {
		return nil
	}
	if err := killProcessTree(p.cmd.Process.Pid); err == nil {
		return nil
	}
	return p.cmd.Process.Kill()
}

type limitedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.limit <= 0 {
		b.limit = maxCapturedOutput
	}
	remaining := b.limit - b.buf.Len()
	if remaining <= 0 {
		return len(p), nil
	}
	if len(p) > remaining {
		_, _ = b.buf.Write(p[:remaining])
		return len(p), nil
	}
	return b.buf.Write(p)
}

func (b *limitedBuffer) String() string { return b.buf.String() }
