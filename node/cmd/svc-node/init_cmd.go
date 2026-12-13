package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/twiptalkapp-stack/svc-network/node/internal/genesis"
	"github.com/twiptalkapp-stack/svc-network/node/internal/home"
	"github.com/twiptalkapp-stack/svc-network/node/internal/keys"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

func cmdInit(args []string) error {
	fs := newFlagSet("init")
	homeDir := fs.String("home", "", "node home directory (required)")
	profile := fs.String("profile", "devnet", "network profile: devnet or mainnet")
	moniker := fs.String("moniker", "svc-node", "node moniker")
	chainID := fs.String("chain-id", "", "chain ID (devnet must start with svc-local-)")
	networkID := fs.String("network-id", "", "network ID (defaults to chain ID)")
	remoteSigner := fs.String("remote-signer", "", "remote signer address (required for mainnet)")
	rpcHost := fs.String("rpc-host", "127.0.0.1", "RPC listen host")
	p2pHost := fs.String("p2p-host", "127.0.0.1", "P2P listen host (mainnet requires a non-loopback host)")
	rpcPort := fs.Int("rpc-port", 27657, "RPC listen port")
	p2pPort := fs.Int("p2p-port", 27656, "P2P listen port")
	abciPort := fs.Int("abci-port", 27658, "ABCI app listen port")
	peers := fs.String("persistent-peers", "", "comma separated nodeid@host:port")
	seeds := fs.String("seeds", "", "comma separated nodeid@host:port")
	timeoutCommit := fs.Duration("timeout-commit", 0, "commit timeout (default: 500ms devnet, 1s mainnet)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *homeDir == "" || *chainID == "" {
		return fmt.Errorf("--home and --chain-id are required")
	}
	if *networkID == "" {
		*networkID = *chainID
	}
	info, err := home.Init(home.InitOptions{
		Home:            *homeDir,
		Profile:         *profile,
		Moniker:         *moniker,
		ChainID:         *chainID,
		NetworkID:       *networkID,
		RemoteSigner:    *remoteSigner,
		RPCHost:         *rpcHost,
		P2PHost:         *p2pHost,
		RPCPort:         *rpcPort,
		P2PPort:         *p2pPort,
		ABCIPort:        *abciPort,
		PersistentPeers: splitList(*peers),
		Seeds:           splitList(*seeds),
		TimeoutCommit:   *timeoutCommit,
	})
	if err != nil {
		return err
	}
	return printJSON(info)
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func cmdKeys(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("keys needs a subcommand: generate or address")
	}
	switch args[0] {
	case "generate":
		fs := newFlagSet("keys generate")
		out := fs.String("out", "", "key file path (required, must not exist)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if *out == "" {
			return fmt.Errorf("--out is required")
		}
		kf, err := keys.Generate()
		if err != nil {
			return err
		}
		if err := keys.SaveNew(*out, kf); err != nil {
			return err
		}
		return printJSON(map[string]string{"address": kf.Address, "path": *out, "type": kf.Type})
	case "address":
		fs := newFlagSet("keys address")
		keyPath := fs.String("key", "", "key file path (required)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if *keyPath == "" {
			return fmt.Errorf("--key is required")
		}
		kf, err := keys.Load(*keyPath)
		if err != nil {
			return err
		}
		return printJSON(map[string]string{"address": kf.Address, "public_key": kf.PublicKey})
	default:
		return fmt.Errorf("unknown keys subcommand %q", args[0])
	}
}

func cmdConfig(args []string) error {
	if len(args) == 0 || args[0] != "peers" {
		return fmt.Errorf("config needs the subcommand: peers")
	}
	fs := newFlagSet("config peers")
	homeDir := fs.String("home", "", "node home directory (required)")
	peers := fs.String("persistent-peers", "", "comma separated nodeid@host:port")
	seeds := fs.String("seeds", "", "comma separated nodeid@host:port")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *homeDir == "" {
		return fmt.Errorf("--home is required")
	}
	if err := home.SetPeers(*homeDir, splitList(*peers), splitList(*seeds)); err != nil {
		return err
	}
	return printJSON(map[string]any{"home": *homeDir, "persistent_peers": splitList(*peers), "seeds": splitList(*seeds)})
}

func cmdGenesis(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("genesis needs a subcommand: build, verify or hash")
	}
	switch args[0] {
	case "build":
		return cmdGenesisBuild(args[1:])
	case "verify":
		fs := newFlagSet("genesis verify")
		file := fs.String("file", "", "genesis file (required)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if *file == "" {
			return fmt.Errorf("--file is required")
		}
		doc, err := genesis.Load(*file)
		if err != nil {
			return err
		}
		if err := genesis.Validate(doc); err != nil {
			return err
		}
		sum, err := genesis.FileSHA256(*file)
		if err != nil {
			return err
		}
		gs, _ := genesis.AppState(doc)
		return printJSON(map[string]any{
			"valid":        true,
			"profile":      gs.Profile,
			"chain_id":     doc.ChainID,
			"network_id":   gs.NetworkID,
			"genesis_time": doc.GenesisTime.UTC().Format(time.RFC3339),
			"sha256":       sum,
			"validators":   len(doc.Validators),
			"allocations":  gs.Allocations,
			"max_supply":   gs.MaxSupply,
		})
	case "hash":
		fs := newFlagSet("genesis hash")
		file := fs.String("file", "", "genesis file (required)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if *file == "" {
			return fmt.Errorf("--file is required")
		}
		sum, err := genesis.FileSHA256(*file)
		if err != nil {
			return err
		}
		fmt.Println(sum)
		return nil
	default:
		return fmt.Errorf("unknown genesis subcommand %q", args[0])
	}
}

// allocationAddress resolves a public address from either an address flag or a
// local key file, so a coordinator can build genesis without allocation keys.
func allocationAddress(id, keyPath, address string) (string, error) {
	if keyPath != "" && address != "" {
		return "", fmt.Errorf("allocation %s has both a key file and an address; use one", id)
	}
	if keyPath != "" {
		kf, err := keys.Load(keyPath)
		if err != nil {
			return "", fmt.Errorf("%s: %w", id, err)
		}
		return kf.Address, nil
	}
	if address == "" {
		return "", fmt.Errorf("allocation %s needs a key file or an address", id)
	}
	if !ledger.ValidAddress(address) {
		return "", fmt.Errorf("allocation %s address %q is not a valid SVC address", id, address)
	}
	return address, nil
}

// parseValidatorSpec parses name:base64_pubkey[:power]. Only public data is
// needed, so genesis can be assembled without validator private keys.
func parseValidatorSpec(spec string) (genesis.Validator, error) {
	parts := strings.Split(spec, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return genesis.Validator{}, fmt.Errorf("want name:base64_pubkey[:power]")
	}
	name := strings.TrimSpace(parts[0])
	if name == "" {
		return genesis.Validator{}, fmt.Errorf("validator name is empty")
	}
	raw, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return genesis.Validator{}, fmt.Errorf("pubkey is not a base64 ed25519 public key")
	}
	power := int64(10)
	if len(parts) == 3 {
		p, err := strconv.ParseInt(parts[2], 10, 64)
		if err != nil || p <= 0 {
			return genesis.Validator{}, fmt.Errorf("power must be a positive integer")
		}
		power = p
	}
	return genesis.Validator{Name: name, PubKeyB64: parts[1], Power: power}, nil
}

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

func cmdGenesisBuild(args []string) error {
	fs := newFlagSet("genesis build")
	chainID := fs.String("chain-id", "svc-local-devnet-1", "devnet chain ID")
	networkID := fs.String("network-id", "svc-local-devnet-1", "network ID")
	genesisTime := fs.String("genesis-time", "", "RFC3339 genesis time (default: now-5s)")
	out := fs.String("out", "genesis.json", "output genesis file")
	treasuryKey := fs.String("treasury-key", "", "treasury key file (or use --treasury-address)")
	founderKey := fs.String("founder-key", "", "founder vesting key file (or use --founder-address)")
	foundersKey := fs.String("founders-key", "", "other-founders vesting key file (or use --founders-address)")
	participationKey := fs.String("participation-key", "", "participation pool key file (or use --participation-address)")
	treasuryAddr := fs.String("treasury-address", "", "treasury address (public; no key file needed)")
	founderAddr := fs.String("founder-address", "", "founder vesting address (public)")
	foundersAddr := fs.String("founders-address", "", "other-founders vesting address (public)")
	participationAddr := fs.String("participation-address", "", "participation pool address (public)")
	stakingConfig := fs.String("staking-config", "", "JSON file with explicit staking params and genesis validators (optional)")
	var validatorHomes stringList
	fs.Var(&validatorHomes, "validator-home", "validator node home (repeatable; reads only its public key)")
	var validatorSpecs stringList
	fs.Var(&validatorSpecs, "validator", "validator name:base64_pubkey[:power] (repeatable; public key only)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var staking *ledger.StakingGenesis
	if *stakingConfig != "" {
		if len(validatorHomes)+len(validatorSpecs) != 0 {
			return fmt.Errorf("--staking-config derives the validator set; do not also pass --validator or --validator-home")
		}
		b, err := os.ReadFile(*stakingConfig)
		if err != nil {
			return fmt.Errorf("--staking-config: %w", err)
		}
		var sg ledger.StakingGenesis
		dec := json.NewDecoder(strings.NewReader(string(b)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&sg); err != nil {
			return fmt.Errorf("--staking-config: %w", err)
		}
		var extra any
		if err := dec.Decode(&extra); err != io.EOF {
			return fmt.Errorf("--staking-config: unexpected trailing data")
		}
		staking = &sg
	} else if len(validatorHomes)+len(validatorSpecs) == 0 {
		return fmt.Errorf("at least one --validator-home, --validator or --staking-config is required")
	}

	gt, err := parseTime(*genesisTime)
	if err != nil {
		return fmt.Errorf("--genesis-time: %w", err)
	}
	allocationKeys := []struct {
		id       string
		path     string
		address  string
		kind     string
		total    string
		tranches uint64
	}{
		{"treasury", *treasuryKey, *treasuryAddr, ledger.KindLiquid, ledger.TreasuryTotal, 0},
		{"founder", *founderKey, *founderAddr, ledger.KindVesting, ledger.FounderTotal, ledger.FounderTranches},
		{"founders", *foundersKey, *foundersAddr, ledger.KindVesting, ledger.FoundersTotal, ledger.FoundersTranches},
		{"participation", *participationKey, *participationAddr, ledger.KindLocked, ledger.ParticipationTotal, 0},
	}
	allocations := make([]ledger.GenesisAllocation, 0, len(allocationKeys))
	seen := map[string]bool{}
	for _, a := range allocationKeys {
		address, err := allocationAddress(a.id, a.path, a.address)
		if err != nil {
			return err
		}
		if seen[address] {
			return fmt.Errorf("allocation addresses must be distinct; %s reuses %s", a.id, address)
		}
		seen[address] = true
		allocations = append(allocations, ledger.GenesisAllocation{
			ID:       a.id,
			Address:  address,
			Total:    a.total,
			Kind:     a.kind,
			Tranches: a.tranches,
		})
	}

	validators := make([]genesis.Validator, 0, len(validatorHomes)+len(validatorSpecs))
	summaries := make([]map[string]any, 0, len(validatorHomes)+len(validatorSpecs))
	for _, spec := range validatorSpecs {
		v, err := parseValidatorSpec(spec)
		if err != nil {
			return fmt.Errorf("--validator %q: %w", spec, err)
		}
		validators = append(validators, v)
		summaries = append(summaries, map[string]any{
			"name": v.Name, "pubkey": v.PubKeyB64, "power": v.Power,
		})
	}
	for i, h := range validatorHomes {
		pub, err := home.ValidatorPubKeyB64(h)
		if err != nil {
			return fmt.Errorf("validator home %s: %w", h, err)
		}
		meta, err := home.LoadMeta(h)
		if err != nil {
			return err
		}
		if meta.ChainID != *chainID {
			return fmt.Errorf("validator home %s was initialised for chain %s, not %s", h, meta.ChainID, *chainID)
		}
		nodeID, err := home.NodeID(h)
		if err != nil {
			return err
		}
		name := meta.Moniker
		if name == "" {
			name = fmt.Sprintf("validator-%d", i)
		}
		validators = append(validators, genesis.Validator{Name: name, PubKeyB64: pub, Power: 10})
		summaries = append(summaries, map[string]any{
			"name": name, "home": h, "node_id": nodeID, "pubkey": pub, "power": 10,
		})
	}
	doc, err := genesis.Build(genesis.Options{
		ChainID:     *chainID,
		NetworkID:   *networkID,
		GenesisTime: gt,
		Validators:  validators,
		Allocations: allocations,
		Staking:     staking,
	})
	if err != nil {
		return err
	}
	if err := doc.SaveAs(*out); err != nil {
		return err
	}
	sum, err := genesis.FileSHA256(*out)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{
		"profile":      ledger.ProfileDevnet,
		"chain_id":     doc.ChainID,
		"network_id":   *networkID,
		"genesis_time": doc.GenesisTime.UTC().Format(time.RFC3339),
		"sha256":       sum,
		"file":         *out,
		"validators":   summaries,
		"allocations":  allocations,
	})
}
