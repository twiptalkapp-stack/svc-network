package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/twiptalkapp-stack/svc-network/node/internal/launch"
)

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

var version = "dev"

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "version" {
		fmt.Println(version)
		return
	}
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "verify":
		err = cmdVerify(os.Args[2:])
	case "prepare":
		err = cmdPrepare(os.Args[2:])
	case "handoff":
		err = cmdHandoff(os.Args[2:])
	case "status":
		err = cmdStatus(os.Args[2:])
	case "backup":
		err = cmdBackup(os.Args[2:])
	case "bundle":
		err = cmdBundle(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "svc-launcher:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  svc-launcher verify --bundle DIR [--trust FILE] [--expect-digest SHA256] [--expect-genesis-sha256 SHA256]
  svc-launcher prepare --bundle DIR --home DIR --role bootstrap|join [flags]
  svc-launcher handoff --home DIR --out FILE
  svc-launcher status --home DIR
  svc-launcher backup --home DIR --out FILE [--include-secrets]
  svc-launcher bundle create --out DIR --chain-id ID --network-id ID --genesis FILE --node-binary FILE --comet-binary FILE --min-validators N [--peer ID@HOST:PORT]`)
}

type verifyOptions struct {
	bundle, trust, expectDigest, expectGenesis string
}

func parseVerifyFlags(args []string) (*verifyOptions, error) {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	o := &verifyOptions{}
	fs.StringVar(&o.bundle, "bundle", "", "bundle directory")
	fs.StringVar(&o.trust, "trust", "", "founder release trust set (required for mainnet)")
	fs.StringVar(&o.expectDigest, "expect-digest", "", "founder-published bundle digest (optional)")
	fs.StringVar(&o.expectGenesis, "expect-genesis-sha256", "", "founder-published genesis SHA-256 (optional)")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if _, err := launch.ParsePinnedHex("--expect-digest", o.expectDigest); err != nil {
		return nil, err
	}
	if _, err := launch.ParsePinnedHex("--expect-genesis-sha256", o.expectGenesis); err != nil {
		return nil, err
	}
	return o, nil
}

func cmdVerify(args []string) error {
	o, err := parseVerifyFlags(args)
	if err != nil {
		return err
	}
	var v *launch.Verified
	if o.trust != "" {
		trust, terr := launch.LoadReleaseTrust(o.trust)
		if terr != nil {
			return terr
		}
		v, err = launch.VerifyBundleWithTrust(o.bundle, trust)
	} else {
		v, err = launch.VerifyBundle(o.bundle)
	}
	if err != nil {
		return err
	}
	wantDigest, _ := launch.ParsePinnedHex("--expect-digest", o.expectDigest)
	wantGenesis, _ := launch.ParsePinnedHex("--expect-genesis-sha256", o.expectGenesis)
	if err := launch.CheckPin("--expect-digest", wantDigest, v.Digest); err != nil {
		return err
	}
	if err := launch.CheckPin("--expect-genesis-sha256", wantGenesis, v.Bundle.GenesisSHA256); err != nil {
		return err
	}
	return printJSON(map[string]any{
		"ok": true, "profile": v.Bundle.Profile, "chain_id": v.Bundle.ChainID,
		"network_id": v.Bundle.NetworkID, "genesis_sha256": v.Bundle.GenesisSHA256,
		"genesis_chain_id": v.GenesisChainID, "genesis_network_id": v.GenesisNetworkID,
		"min_validators": v.Bundle.MinValidators, "digest": v.Digest,
		"signed":  v.Bundle.Signature != nil || len(v.Bundle.Signatures) > 0,
		"trusted": v.Trusted, "signers": v.Signers,
		"digest_pinned":  wantDigest != "",
		"genesis_pinned": wantGenesis != "",
	})
}

type stringList []string

func (s *stringList) String() string { return fmt.Sprint([]string(*s)) }
func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

func cmdPrepare(args []string) error {
	fs := flag.NewFlagSet("prepare", flag.ContinueOnError)
	bundle := fs.String("bundle", "", "bundle directory")
	homeDir := fs.String("home", "", "node home")
	moniker := fs.String("moniker", "svc-validator", "moniker")
	role := fs.String("role", "join", "bootstrap or join")
	advertise := fs.String("advertise-host", "127.0.0.1", "public P2P host for the handoff")
	rpcHost := fs.String("rpc-host", "127.0.0.1", "RPC listen host")
	p2pHost := fs.String("p2p-host", "0.0.0.0", "P2P listen host")
	rpcPort := fs.Int("rpc-port", 0, "RPC port")
	p2pPort := fs.Int("p2p-port", 0, "P2P port")
	abciPort := fs.Int("abci-port", 0, "ABCI port")
	reuse := fs.Bool("reuse-home", false, "use an existing initialised home")
	ack := fs.Bool("ack-start-without-quorum", false, "acknowledge that the bootstrap node will wait for quorum")
	handoffOut := fs.String("handoff-out", "", "write a public handoff file")
	var seeds stringList
	fs.Var(&seeds, "seed", "bootstrap seed nodeid@host:port (repeatable)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	st, err := launch.Prepare(launch.PrepareOptions{
		BundleDir: *bundle, Home: *homeDir, Moniker: *moniker, Role: *role,
		AdvertiseHost: *advertise, RPCHost: *rpcHost, P2PHost: *p2pHost,
		RPCPort: *rpcPort, P2PPort: *p2pPort, ABCIPort: *abciPort,
		ReuseHome: *reuse, AckStartWithoutQuorum: *ack, Seeds: seeds, HandoffOut: *handoffOut,
	})
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"ok": true, "state": st, "handoff": *handoffOut})
}

func cmdHandoff(args []string) error {
	fs := flag.NewFlagSet("handoff", flag.ContinueOnError)
	homeDir := fs.String("home", "", "node home")
	out := fs.String("out", "", "output file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := launch.WriteHandoff(*homeDir, *out); err != nil {
		return err
	}
	return printJSON(map[string]any{"ok": true, "out": *out})
}

func cmdStatus(args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	homeDir := fs.String("home", "", "node home")
	if err := fs.Parse(args); err != nil {
		return err
	}
	st, err := launch.GetStatus(*homeDir)
	if err != nil {
		return err
	}
	return printJSON(st)
}

func cmdBackup(args []string) error {
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	homeDir := fs.String("home", "", "node home")
	out := fs.String("out", "", "zip output")
	includeSecrets := fs.Bool("include-secrets", false, "include validator and node keys")
	if err := fs.Parse(args); err != nil {
		return err
	}
	res, err := launch.Backup(*homeDir, *out, *includeSecrets)
	if err != nil {
		return err
	}
	return printJSON(res)
}

func cmdBundle(args []string) error {
	if len(args) == 0 || args[0] != "create" {
		return fmt.Errorf("bundle needs the subcommand: create")
	}
	fs := flag.NewFlagSet("bundle create", flag.ContinueOnError)
	out := fs.String("out", "", "bundle directory")
	chainID := fs.String("chain-id", "", "local chain ID")
	networkID := fs.String("network-id", "", "local network ID")
	genesis := fs.String("genesis", "", "genesis file")
	nodeBinary := fs.String("node-binary", "", "svc-node binary")
	cometBinary := fs.String("comet-binary", "", "cometbft binary")
	minValidators := fs.Int("min-validators", 0, "minimum validator count before activation")
	allowSingle := fs.Bool("allow-single-validator", false, "record an explicit single-validator bootstrap policy")
	note := fs.String("note", "", "bootstrap policy note")
	var peers stringList
	fs.Var(&peers, "peer", "seed peer nodeid@host:port (repeatable)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	b, err := launch.CreateBundle(launch.CreateOptions{
		OutDir: *out, ChainID: *chainID, NetworkID: *networkID, GenesisPath: *genesis,
		NodeBinary: *nodeBinary, CometBinary: *cometBinary, MinValidators: *minValidators,
		Peers: peers, AllowSingle: *allowSingle, Note: *note,
	})
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"ok": true, "bundle": b})
}
