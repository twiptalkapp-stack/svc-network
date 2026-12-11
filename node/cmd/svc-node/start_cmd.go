package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	abciserver "github.com/cometbft/cometbft/abci/server"

	"github.com/twiptalkapp-stack/svc-network/node/internal/app"
	"github.com/twiptalkapp-stack/svc-network/node/internal/genesis"
	"github.com/twiptalkapp-stack/svc-network/node/internal/home"
	"github.com/twiptalkapp-stack/svc-network/node/internal/keys"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

func cmdStart(args []string) error {
	fs := newFlagSet("start")
	homeDir := fs.String("home", "", "node home directory (required)")
	cometPath := fs.String("cometbft", "", "path to the CometBFT binary (default: next to svc-node or on PATH)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *homeDir == "" {
		return fmt.Errorf("--home is required")
	}
	paths := home.New(*homeDir)
	if err := keys.RequirePlaintextIfVault(paths.ValidatorKeyVaultFile(), paths.ValidatorKeyFile()); err != nil {
		return fmt.Errorf("refuse to start: %w", err)
	}
	meta, err := home.LoadMeta(*homeDir)
	if err != nil {
		return err
	}
	if meta.Profile != ledger.ProfileDevnet {
		return fmt.Errorf("refuse to start: node home profile %q is not devnet", meta.Profile)
	}
	doc, err := genesis.Load(paths.GenesisFile())
	if err != nil {
		return fmt.Errorf("load genesis: %w", err)
	}
	if err := genesis.Validate(doc); err != nil {
		return fmt.Errorf("refuse to start: %w", err)
	}
	gs, err := genesis.AppState(doc)
	if err != nil {
		return err
	}
	if gs.Profile != ledger.ProfileDevnet {
		return fmt.Errorf("refuse to start: app_state profile %q is not devnet", gs.Profile)
	}
	if doc.ChainID != meta.ChainID {
		return fmt.Errorf("genesis chain_id %s does not match node home chain_id %s", doc.ChainID, meta.ChainID)
	}
	if gs.NetworkID != meta.NetworkID {
		return fmt.Errorf("genesis network_id %s does not match node home network_id %s", gs.NetworkID, meta.NetworkID)
	}
	sum, err := genesis.FileSHA256(paths.GenesisFile())
	if err != nil {
		return err
	}
	application, err := app.New(paths.AppStateFile())
	if err != nil {
		return err
	}
	addr := fmt.Sprintf("tcp://127.0.0.1:%d", meta.ABCIPort)
	srv, err := abciserver.NewServer(addr, "socket", application)
	if err != nil {
		return fmt.Errorf("start ABCI server: %w", err)
	}
	if err := srv.Start(); err != nil {
		return fmt.Errorf("start ABCI server: %w", err)
	}
	defer srv.Stop()

	comet, err := findCometBFT(*cometPath)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "svc-node %s local devnet\n", version)
	fmt.Fprintf(os.Stderr, "  chain_id     : %s\n", doc.ChainID)
	fmt.Fprintf(os.Stderr, "  network_id   : %s\n", gs.NetworkID)
	fmt.Fprintf(os.Stderr, "  genesis_sha  : %s\n", sum)
	fmt.Fprintf(os.Stderr, "  home         : %s\n", *homeDir)
	fmt.Fprintf(os.Stderr, "  abci         : %s\n", addr)
	fmt.Fprintf(os.Stderr, "  rpc port     : %d\n", meta.RPCPort)
	fmt.Fprintf(os.Stderr, "  p2p port     : %d\n", meta.P2PPort)
	fmt.Fprintf(os.Stderr, "  cometbft     : %s\n", comet)

	cmd := exec.Command(comet, "start", "--home", *homeDir, "--proxy_app", addr)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	setProcAttr(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start cometbft: %w", err)
	}
	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-sigCh:
		terminateProcess(cmd)
		select {
		case <-done:
		case <-time.After(15 * time.Second):
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
		}
		return nil
	}
}

func cmdABCI(args []string) error {
	fs := newFlagSet("abci")
	homeDir := fs.String("home", "", "node home directory (required)")
	listen := fs.String("listen", "", "ABCI listen address (default tcp://127.0.0.1:<abci_port>)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *homeDir == "" {
		return fmt.Errorf("--home is required")
	}
	meta, err := home.LoadMeta(*homeDir)
	if err != nil {
		return err
	}
	if *listen == "" {
		*listen = fmt.Sprintf("tcp://127.0.0.1:%d", meta.ABCIPort)
	}
	application, err := app.New(home.New(*homeDir).AppStateFile())
	if err != nil {
		return err
	}
	srv, err := abciserver.NewServer(*listen, "socket", application)
	if err != nil {
		return err
	}
	if err := srv.Start(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "svc-abci listening on %s\n", *listen)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh
	return srv.Stop()
}

func findCometBFT(explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	if env := os.Getenv("SVC_COMETBFT"); env != "" {
		return env, nil
	}
	name := "cometbft"
	if runtime.GOOS == "windows" {
		name = "cometbft.exe"
	}
	if exe, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exe), name)
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate, nil
		}
	}
	return exec.LookPath(name)
}
