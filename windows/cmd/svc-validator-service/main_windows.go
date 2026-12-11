//go:build windows

// Command svc-validator-service hosts the least-privilege background service
// that owns the node process and the local named-pipe endpoint.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/windows/svc"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/ipc"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/service"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/settings"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/winsec"
)

const (
	serviceName = "SvcValidator"
	displayName = "SVC Validator Service"
	description = "Supervises the SVC validator node and exposes a least-privilege local dashboard interface. Keys stay with the node."
	version     = "0.1.0"
)

func main() {
	console := flag.Bool("console", false, "run in the foreground for development")
	install := flag.Bool("install", false, "create the Windows service (administrator)")
	uninstall := flag.Bool("uninstall", false, "stop and delete the Windows service (administrator)")
	enableAutoStart := flag.Bool("enable-autostart", false, "set the service to start automatically after explicit consent (administrator)")
	disableAutoStart := flag.Bool("disable-autostart", false, "set the service to manual start (administrator)")
	printPaths := flag.Bool("print-paths", false, "print resolved paths and exit")
	showVersion := flag.Bool("version", false, "print version and exit")
	disableProvision := flag.Bool("disable-devnet-provision", false, "do not let the dashboard initialize a disposable local devnet")
	devnetHome := flag.String("devnet-home", "", "devnet data folder (default: %ProgramData%\\SVC\\Validator\\nodes\\devnet)")
	rpcPort := flag.Int("devnet-rpc-port", 27657, "local devnet CometBFT RPC port")
	p2pPort := flag.Int("devnet-p2p-port", 27656, "local devnet CometBFT P2P port")
	abciPort := flag.Int("devnet-abci-port", 27658, "local devnet ABCI port")
	_ = flag.Bool("service", false, "run as a Windows service (used by the service manager)")
	flag.Parse()

	switch {
	case *showVersion:
		fmt.Printf("svc-validator-service %s\n", version)
		return
	case *printPaths:
		printResolvedPaths()
		return
	case *install:
		if err := installService(installOptions{
			EnableProvision: !*disableProvision,
			DevnetHome:      *devnetHome,
			RPCPort:         *rpcPort,
			P2PPort:         *p2pPort,
			ABCIPort:        *abciPort,
		}); err != nil {
			fatal(err)
		}
		return
	case *uninstall:
		if err := uninstallService(); err != nil {
			fatal(err)
		}
		return
	case *enableAutoStart:
		if err := setAutoStart(true); err != nil {
			fatal(err)
		}
		return
	case *disableAutoStart:
		if err := setAutoStart(false); err != nil {
			fatal(err)
		}
		return
	case *console:
		if err := runConsole(); err != nil {
			fatal(err)
		}
		return
	}

	isService, err := svc.IsWindowsService()
	if err != nil {
		fatal(fmt.Errorf("cannot determine service context: %w", err))
	}
	if !isService {
		fatal(fmt.Errorf("not running as a Windows service; use --console for development or --install to register the service"))
	}
	if err := svc.Run(serviceName, &serviceHandler{}); err != nil {
		fatal(err)
	}
}

func resolvedPaths() settings.Paths {
	base := os.Getenv("ProgramData")
	if base == "" {
		base = `C:\ProgramData`
	}
	exe, err := os.Executable()
	if err != nil {
		exe = `C:\Program Files\SVC\Validator\svc-validator-service.exe`
	}
	return settings.Paths{
		Base:   filepath.Join(base, "SVC", "Validator"),
		ExeDir: filepath.Dir(exe),
	}
}

func newController(paths settings.Paths) *service.Controller {
	return service.NewController(service.Options{
		Version:      version,
		Paths:        paths,
		SettingsPath: filepath.Join(paths.Base, "service.json"),
		ConsentPath:  filepath.Join(paths.Base, "auto-start-consent.json"),
		LogsDir:      filepath.Join(paths.Base, "logs"),
	})
}

func printResolvedPaths() {
	p := resolvedPaths()
	fmt.Printf("base=%s\n", p.Base)
	fmt.Printf("settings=%s\n", filepath.Join(p.Base, "service.json"))
	fmt.Printf("consent=%s\n", filepath.Join(p.Base, "auto-start-consent.json"))
	fmt.Printf("logs=%s\n", filepath.Join(p.Base, "logs"))
	fmt.Printf("pipe=%s\n", ipc.PipeName)
	fmt.Printf("service_account=NT SERVICE\\%s\n", serviceName)
	fmt.Printf("service_account_sid=%s\n", winsec.VirtualServiceSID(serviceName))
}

type serviceHandler struct {
	mu   sync.Mutex
	srv  *ipc.PipeServer
	ctrl *service.Controller
}

func (h *serviceHandler) Execute(args []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	changes <- svc.Status{State: svc.StartPending}

	paths := resolvedPaths()
	ctrl := newController(paths)
	handler := &service.Handler{Controller: ctrl, Version: version}
	srv, err := ipc.Listen(ipc.PipeName, handler, ipc.DefaultTimeout)
	if err != nil {
		changes <- svc.Status{State: svc.Stopped}
		return false, 1
	}
	h.mu.Lock()
	h.srv = srv
	h.ctrl = ctrl
	h.mu.Unlock()

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve() }()
	changes <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}

	for {
		select {
		case cr, ok := <-r:
			if !ok {
				_ = srv.Close()
				ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
				ctrl.Close(ctx)
				cancel()
				return false, 0
			}
			switch cr.Cmd {
			case svc.Interrogate:
				changes <- cr.CurrentStatus
			case svc.Stop, svc.Shutdown:
				changes <- svc.Status{State: svc.StopPending}
				_ = srv.Close()
				ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
				ctrl.Close(ctx)
				cancel()
				changes <- svc.Status{State: svc.Stopped}
				return false, 0
			}
		case err := <-serveErr:
			_ = srv.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
			ctrl.Close(ctx)
			cancel()
			changes <- svc.Status{State: svc.Stopped}
			if err != nil {
				return false, 1
			}
			return false, 0
		}
	}
}

func runConsole() error {
	paths := resolvedPaths()
	ctrl := newController(paths)
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		ctrl.Close(closeCtx)
	}()
	handler := &service.Handler{Controller: ctrl, Version: version}
	srv, err := ipc.Listen(ipc.PipeName, handler, ipc.DefaultTimeout)
	if err != nil {
		return err
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve() }()
	fmt.Printf("SVC Validator service (console) listening on %s\n", ipc.PipeName)
	fmt.Printf("data root: %s\n", paths.Base)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-serveErr:
		if err != nil {
			return err
		}
		return nil
	case <-ctx.Done():
	}
	_ = srv.Close()
	return nil
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
