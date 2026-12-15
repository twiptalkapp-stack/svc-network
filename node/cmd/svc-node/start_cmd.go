package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	abciserver "github.com/cometbft/cometbft/abci/server"
	cmttypes "github.com/cometbft/cometbft/types"

	"github.com/twiptalkapp-stack/svc-network/node/internal/app"
	"github.com/twiptalkapp-stack/svc-network/node/internal/genesis"
	"github.com/twiptalkapp-stack/svc-network/node/internal/home"
	"github.com/twiptalkapp-stack/svc-network/node/internal/keys"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
	"github.com/twiptalkapp-stack/svc-network/node/internal/mainnet"
)

type startInputs struct {
	paths      home.Paths
	meta       *home.Meta
	doc        *cmttypes.GenesisDoc
	gs         *ledger.GenesisState
	genesisSHA string
}

func loadStartInputs(homeDir string, ackMainnet bool, pinnedDigest string) (*startInputs, error) {
	paths := home.New(homeDir)
	meta, err := home.LoadMeta(homeDir)
	if err != nil {
		return nil, err
	}
	switch meta.Profile {
	case ledger.ProfileDevnet:
		if err := keys.RequirePlaintextIfVault(paths.ValidatorKeyVaultFile(), paths.ValidatorKeyFile()); err != nil {
			return nil, fmt.Errorf("refuse to start: %w", err)
		}
	case ledger.ProfileMainnet:
		if !ackMainnet {
			return nil, fmt.Errorf("refuse to start: mainnet profile requires --ack-mainnet")
		}
		if strings.TrimSpace(meta.RemoteSigner) == "" {
			return nil, fmt.Errorf("refuse to start: mainnet home has no remote signer")
		}
		if err := home.ValidateRemoteSigner(meta.RemoteSigner); err != nil {
			return nil, fmt.Errorf("refuse to start: %w", err)
		}
		for _, f := range []string{paths.ValidatorKeyFile(), paths.ValidatorKeyVaultFile()} {
			if _, err := os.Stat(f); err == nil {
				return nil, fmt.Errorf("refuse to start: mainnet home contains a local validator key; use the configured remote signer")
			}
		}
		if err := home.CheckMainnetConsensusConfig(paths); err != nil {
			return nil, fmt.Errorf("refuse to start: %w", err)
		}
		if err := home.CheckMainnetMempoolLimits(paths); err != nil {
			return nil, fmt.Errorf("refuse to start: %w", err)
		}
	default:
		return nil, fmt.Errorf("refuse to start: unsupported node home profile %q", meta.Profile)
	}
	doc, err := genesis.Load(paths.GenesisFile())
	if err != nil {
		return nil, fmt.Errorf("load genesis: %w", err)
	}
	if err := genesis.Validate(doc); err != nil {
		return nil, fmt.Errorf("refuse to start: %w", err)
	}
	gs, err := genesis.AppState(doc)
	if err != nil {
		return nil, err
	}
	if gs.Profile != meta.Profile {
		return nil, fmt.Errorf("refuse to start: app_state profile %q does not match node home profile %q", gs.Profile, meta.Profile)
	}
	if doc.ChainID != meta.ChainID {
		return nil, fmt.Errorf("genesis chain_id %s does not match node home chain_id %s", doc.ChainID, meta.ChainID)
	}
	if gs.NetworkID != meta.NetworkID {
		return nil, fmt.Errorf("genesis network_id %s does not match node home network_id %s", gs.NetworkID, meta.NetworkID)
	}
	sum, err := genesis.FileSHA256(paths.GenesisFile())
	if err != nil {
		return nil, err
	}
	if meta.Profile == ledger.ProfileMainnet {
		manifestPath := filepath.Join(paths.ConfigDir(), "mainnet-manifest.json")
		m, err := loadMainnetManifest(manifestPath)
		if err != nil {
			return nil, fmt.Errorf("refuse to start: %w", err)
		}
		if err := mainnet.Validate(m); err != nil {
			return nil, fmt.Errorf("refuse to start: mainnet manifest: %w", err)
		}
		if strings.TrimSpace(pinnedDigest) == "" {
			return nil, fmt.Errorf("refuse to start: mainnet requires --manifest-digest with the founder-published manifest SHA-256")
		}
		digest, err := mainnet.Digest(m)
		if err != nil {
			return nil, fmt.Errorf("refuse to start: mainnet manifest digest: %w", err)
		}
		if !strings.EqualFold(strings.TrimSpace(pinnedDigest), digest) {
			return nil, fmt.Errorf("refuse to start: mainnet manifest digest %s does not match pinned %s", digest, strings.TrimSpace(pinnedDigest))
		}
		if m.ChainID != meta.ChainID || m.NetworkID != meta.NetworkID {
			return nil, fmt.Errorf("refuse to start: mainnet manifest identity does not match node home")
		}
		if err := mainnet.ValidateGenesisDoc(m, doc); err != nil {
			return nil, fmt.Errorf("refuse to start: %w", err)
		}
		sidecar, err := os.ReadFile(paths.GenesisFile() + ".sha256")
		if err != nil {
			return nil, fmt.Errorf("refuse to start: read genesis sha256 sidecar: %w", err)
		}
		if strings.TrimSpace(string(sidecar)) != sum {
			return nil, fmt.Errorf("refuse to start: genesis sha256 %s does not match sidecar %s", sum, strings.TrimSpace(string(sidecar)))
		}
	}
	if err := verifyAppStateIdentity(paths, doc, gs); err != nil {
		return nil, err
	}
	if err := enforceSupervisorPins(meta, sum); err != nil {
		return nil, err
	}
	return &startInputs{paths: paths, meta: meta, doc: doc, gs: gs, genesisSHA: sum}, nil
}

// verifyAppStateIdentity refuses to start over app state that belongs to a
// different chain. InitChain only runs on an empty state, so a restored backup
// or a swapped genesis would otherwise be applied to foreign state.
func verifyAppStateIdentity(paths home.Paths, doc *cmttypes.GenesisDoc, gs *ledger.GenesisState) error {
	path := paths.AppStateFile()
	st, err := ledger.LoadState(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("refuse to start: app state %s is unreadable: %w", path, err)
	}
	if st.ChainID != doc.ChainID || st.NetworkID != gs.NetworkID || st.Profile != gs.Profile {
		return fmt.Errorf("refuse to start: app state belongs to chain %q network %q profile %q, but this home is chain %q network %q profile %q", st.ChainID, st.NetworkID, st.Profile, doc.ChainID, gs.NetworkID, gs.Profile)
	}
	return nil
}

// enforceSupervisorPins honours the identity the Windows control plane exported
// after its own validation, so a home or genesis file swapped between that
// check and this start cannot run under the wrong identity.
func enforceSupervisorPins(meta *home.Meta, genesisSHA string) error {
	if want := strings.TrimSpace(os.Getenv("SVC_CHAIN_ID")); want != "" && want != meta.ChainID {
		return fmt.Errorf("refuse to start: SVC_CHAIN_ID %s does not match node home chain_id %s", want, meta.ChainID)
	}
	if want := strings.TrimSpace(os.Getenv("SVC_GENESIS_SHA256")); want != "" && !strings.EqualFold(want, genesisSHA) {
		return fmt.Errorf("refuse to start: SVC_GENESIS_SHA256 %s does not match genesis file %s", want, genesisSHA)
	}
	return nil
}

// reportStartChecks prints what a real start would use, after passing the same
// gate a real start passes. It touches no app state and needs no CometBFT binary.
func reportStartChecks(homeDir string, in *startInputs) error {
	out := map[string]any{
		"ok":             true,
		"check_only":     true,
		"home":           homeDir,
		"profile":        in.meta.Profile,
		"chain_id":       in.meta.ChainID,
		"network_id":     in.meta.NetworkID,
		"genesis_sha256": in.genesisSHA,
		"rpc_port":       in.meta.RPCPort,
		"p2p_port":       in.meta.P2PPort,
		"abci_port":      in.meta.ABCIPort,
	}
	if in.meta.RemoteSigner != "" {
		out["remote_signer"] = in.meta.RemoteSigner
	}
	return printJSON(out)
}

func loadMainnetManifest(path string) (*mainnet.Manifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("mainnet manifest: %w", err)
	}
	defer f.Close()
	return mainnet.Decode(f)
}

func cmdStart(args []string) error {
	fs := newFlagSet("start")
	homeDir := fs.String("home", "", "node home directory (required)")
	cometPath := fs.String("cometbft", "", "path to the CometBFT binary (default: next to svc-node or on PATH)")
	ackMainnet := fs.Bool("ack-mainnet", false, "required to start a mainnet-profile home")
	manifestDigest := fs.String("manifest-digest", "", "founder-published SHA-256 of the mainnet manifest (required for mainnet)")
	checkOnly := fs.Bool("check-only", false, "run every start check and exit without starting the node")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *homeDir == "" {
		return fmt.Errorf("--home is required")
	}
	inputs, err := loadStartInputs(*homeDir, *ackMainnet, *manifestDigest)
	if err != nil {
		return err
	}
	if *checkOnly {
		return reportStartChecks(*homeDir, inputs)
	}
	paths, meta, doc, gs, sum := inputs.paths, inputs.meta, inputs.doc, inputs.gs, inputs.genesisSHA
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
	fmt.Fprintf(os.Stderr, "svc-node %s %s\n", version, meta.Profile)
	fmt.Fprintf(os.Stderr, "  chain_id     : %s\n", doc.ChainID)
	fmt.Fprintf(os.Stderr, "  network_id   : %s\n", gs.NetworkID)
	fmt.Fprintf(os.Stderr, "  genesis_sha  : %s\n", sum)
	fmt.Fprintf(os.Stderr, "  home         : %s\n", *homeDir)
	fmt.Fprintf(os.Stderr, "  abci         : %s\n", addr)
	fmt.Fprintf(os.Stderr, "  rpc port     : %d\n", meta.RPCPort)
	fmt.Fprintf(os.Stderr, "  p2p port     : %d\n", meta.P2PPort)
	if meta.Profile == ledger.ProfileMainnet {
		fmt.Fprintf(os.Stderr, "  remote signer: %s\n", meta.RemoteSigner)
	}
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
	ackMainnet := fs.Bool("ack-mainnet", false, "required for a mainnet-profile home")
	manifestDigest := fs.String("manifest-digest", "", "founder-published SHA-256 of the mainnet manifest (required for mainnet)")
	checkOnly := fs.Bool("check-only", false, "run every start check and exit without starting the node")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *homeDir == "" {
		return fmt.Errorf("--home is required")
	}
	inputs, err := loadStartInputs(*homeDir, *ackMainnet, *manifestDigest)
	if err != nil {
		return err
	}
	if *checkOnly {
		return reportStartChecks(*homeDir, inputs)
	}
	meta := inputs.meta
	if *listen == "" {
		*listen = fmt.Sprintf("tcp://127.0.0.1:%d", meta.ABCIPort)
	}
	application, err := app.New(inputs.paths.AppStateFile())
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
