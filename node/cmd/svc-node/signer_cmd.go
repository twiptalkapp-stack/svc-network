package main

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	cmtlog "github.com/cometbft/cometbft/libs/log"
	"github.com/cometbft/cometbft/privval"

	"github.com/twiptalkapp-stack/svc-network/node/internal/signer"
)

func cmdSigner(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: svc-node signer status|serve")
	}
	switch args[0] {
	case "status":
		return cmdSignerStatus(args[1:])
	case "serve":
		return cmdSignerServe(args[1:])
	default:
		return fmt.Errorf("usage: svc-node signer status|serve")
	}
}

func cmdSignerStatus(args []string) error {
	fs := newFlagSet("signer status")
	state := fs.String("state", "", "signing watermark file (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *state == "" {
		return fmt.Errorf("--state is required")
	}
	st, err := signer.ReadState(*state)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{
		"ok": true, "state": *state, "schema_version": st.SchemaVersion,
		"chain_id": st.ChainID, "public_key": st.PublicKey,
		"height": st.Height, "round": st.Round, "step": st.Step.String(),
		"reserved": st.Reserved, "signature_present": st.Signature != "",
	})
}

func cmdSignerServe(args []string) error {
	fs := newFlagSet("signer serve")
	node := fs.String("node", "", "node priv_validator_laddr, for example tcp://127.0.0.1:26659 (required)")
	chainID := fs.String("chain-id", "", "chain ID (required)")
	keyPath := fs.String("key", "", "devnet priv_validator_key.json (dev-only; production must use an HSM adapter)")
	statePath := fs.String("state", "", "signing watermark file (required)")
	remoteEndpoint := fs.String("remote-endpoint", "", "HTTPS remote signer base URL")
	remotePubKey := fs.String("remote-pubkey", "", "base64 ed25519 public key of the remote or command signer")
	remoteCA := fs.String("remote-ca", "", "PEM CA bundle for the remote signer")
	commandPath := fs.String("command", "", "absolute path to an HSM, TPM or KMS helper")
	commandMode := fs.String("command-mode", "hsm", "hsm, tpm, kms or command label")
	allowNonDevnet := fs.Bool("allow-non-devnet", false, "explicitly allow a non-svc-local chain for an external signer")
	var commandArgs stringList
	fs.Var(&commandArgs, "command-arg", "helper argument (repeatable)")
	dryRun := fs.Bool("dry-run", false, "validate configuration and print public identity, then exit")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *node == "" || *chainID == "" || *statePath == "" {
		return fmt.Errorf("--node, --chain-id and --state are required")
	}
	external := *remoteEndpoint != "" || *commandPath != ""
	if !strings.HasPrefix(*chainID, "svc-local-") && !external {
		return fmt.Errorf("refuse to serve a file signer for chain %q: the file signer is devnet-only", *chainID)
	}
	configured := 0
	for _, v := range []string{*keyPath, *remoteEndpoint, *commandPath} {
		if v != "" {
			configured++
		}
	}
	if configured != 1 {
		return fmt.Errorf("configure exactly one of --key, --remote-endpoint or --command")
	}
	if !strings.HasPrefix(*chainID, "svc-local-") && !*allowNonDevnet {
		return fmt.Errorf("refuse to serve an external signer for non-devnet chain %q without --allow-non-devnet", *chainID)
	}
	var (
		key   *signer.FileSigner
		ext   signer.Signer
		guard *signer.Guard
		err   error
	)
	if *keyPath != "" {
		key, err = signer.NewFileSigner(*keyPath)
		if err != nil {
			return err
		}
		ext = key
	} else {
		pub, err := base64.StdEncoding.DecodeString(*remotePubKey)
		if err != nil || len(pub) != ed25519.PublicKeySize {
			return fmt.Errorf("--remote-pubkey must be a base64 ed25519 public key")
		}
		if *remoteEndpoint != "" {
			httpClient, err := newSignerHTTPClient(*remoteCA)
			if err != nil {
				return err
			}
			ext, err = signer.NewRemoteSigner(*remoteEndpoint, ed25519.PublicKey(pub), httpClient, 15*time.Second)
			if err != nil {
				return err
			}
		} else {
			ext, err = signer.NewCommandSigner(*commandPath, commandArgs, ed25519.PublicKey(pub), *commandMode, 15*time.Second, nil)
			if err != nil {
				return err
			}
		}
	}
	guard, err = signer.NewGuard(ext, *statePath, *chainID)
	if err != nil {
		return err
	}
	defer guard.Close()
	if key != nil {
		defer key.Close()
	}
	pv, err := signer.NewPrivValidator(guard, *chainID)
	if err != nil {
		return err
	}
	pub, err := pv.GetPubKey()
	if err != nil {
		return err
	}
	info := map[string]any{
		"ok": true, "node": *node, "chain_id": *chainID, "mode": guard.Mode(),
		"public_key": base64.StdEncoding.EncodeToString(pub.Bytes()),
		"address":    strings.ToUpper(fmt.Sprintf("%X", pub.Address())),
		"state":      *statePath,
	}
	if *dryRun {
		info["dry_run"] = true
		return printJSON(info)
	}

	dialer, err := socketDialer(*node)
	if err != nil {
		return err
	}
	logger := cmtlog.NewTMLogger(cmtlog.NewSyncWriter(os.Stderr))
	endpoint := privval.NewSignerDialerEndpoint(logger, dialer)
	server := privval.NewSignerServer(endpoint, *chainID, pv)
	if err := server.Start(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "svc signer: mode=%s chain_id=%s node=%s\n", guard.Mode(), *chainID, *node)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	server.Stop()
	return nil
}

func newSignerHTTPClient(caPath string) (*http.Client, error) {
	if caPath == "" {
		return nil, nil
	}
	pem, err := os.ReadFile(caPath)
	if err != nil {
		return nil, fmt.Errorf("read remote signer CA: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("remote signer CA file contains no PEM certificates")
	}
	return &http.Client{
		Timeout: 15 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12},
		},
	}, nil
}

func socketDialer(addr string) (privval.SocketDialer, error) {
	network := "tcp"
	target := addr
	switch {
	case strings.HasPrefix(addr, "tcp://"):
		target = strings.TrimPrefix(addr, "tcp://")
	case strings.HasPrefix(addr, "unix://"):
		network = "unix"
		target = strings.TrimPrefix(addr, "unix://")
	case strings.Contains(addr, "://"):
		return nil, fmt.Errorf("unsupported signer endpoint scheme in %q", addr)
	}
	if target == "" {
		return nil, fmt.Errorf("empty signer endpoint")
	}
	return func() (net.Conn, error) {
		return net.DialTimeout(network, target, 5*time.Second)
	}, nil
}
