package main

import (
	"fmt"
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
	moniker := fs.String("moniker", "svc-node", "node moniker")
	chainID := fs.String("chain-id", "", "devnet chain ID (must start with svc-local-)")
	networkID := fs.String("network-id", "", "network ID (defaults to chain ID)")
	rpcHost := fs.String("rpc-host", "127.0.0.1", "RPC listen host")
	p2pHost := fs.String("p2p-host", "127.0.0.1", "P2P listen host")
	rpcPort := fs.Int("rpc-port", 27657, "RPC listen port")
	p2pPort := fs.Int("p2p-port", 27656, "P2P listen port")
	abciPort := fs.Int("abci-port", 27658, "ABCI app listen port")
	peers := fs.String("persistent-peers", "", "comma separated nodeid@host:port")
	seeds := fs.String("seeds", "", "comma separated nodeid@host:port")
	timeoutCommit := fs.Duration("timeout-commit", 500*time.Millisecond, "devnet commit timeout")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *homeDir == "" || *chainID == "" {
		return fmt.Errorf("--home and --chain-id are required")
	}
	if !strings.HasPrefix(*chainID, "svc-local-") {
		return fmt.Errorf("--chain-id must start with svc-local- (this build only supports the local devnet profile)")
	}
	if *networkID == "" {
		*networkID = *chainID
	}
	info, err := home.Init(home.InitOptions{
		Home:            *homeDir,
		Moniker:         *moniker,
		ChainID:         *chainID,
		NetworkID:       *networkID,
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
	treasuryKey := fs.String("treasury-key", "", "treasury key file (required)")
	founderKey := fs.String("founder-key", "", "founder vesting key file (required)")
	foundersKey := fs.String("founders-key", "", "other-founders vesting key file (required)")
	participationKey := fs.String("participation-key", "", "participation pool key file (required)")
	var validatorHomes stringList
	fs.Var(&validatorHomes, "validator-home", "validator node home (repeatable, required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if len(validatorHomes) == 0 {
		return fmt.Errorf("at least one --validator-home is required")
	}
	for name, path := range map[string]string{
		"treasury-key": *treasuryKey, "founder-key": *founderKey,
		"founders-key": *foundersKey, "participation-key": *participationKey,
	} {
		if path == "" {
			return fmt.Errorf("--%s is required", name)
		}
	}
	gt, err := parseTime(*genesisTime)
	if err != nil {
		return fmt.Errorf("--genesis-time: %w", err)
	}
	allocationKeys := []struct {
		id       string
		path     string
		kind     string
		total    string
		tranches uint64
	}{
		{"treasury", *treasuryKey, ledger.KindLiquid, ledger.TreasuryTotal, 0},
		{"founder", *founderKey, ledger.KindVesting, ledger.FounderTotal, ledger.FounderTranches},
		{"founders", *foundersKey, ledger.KindVesting, ledger.FoundersTotal, ledger.FoundersTranches},
		{"participation", *participationKey, ledger.KindLocked, ledger.ParticipationTotal, 0},
	}
	allocations := make([]ledger.GenesisAllocation, 0, len(allocationKeys))
	seen := map[string]bool{}
	for _, a := range allocationKeys {
		kf, err := keys.Load(a.path)
		if err != nil {
			return fmt.Errorf("%s: %w", a.id, err)
		}
		if seen[kf.Address] {
			return fmt.Errorf("allocation addresses must be distinct; %s reuses %s", a.id, kf.Address)
		}
		seen[kf.Address] = true
		allocations = append(allocations, ledger.GenesisAllocation{
			ID:       a.id,
			Address:  kf.Address,
			Total:    a.total,
			Kind:     a.kind,
			Tranches: a.tranches,
		})
	}
	validators := make([]genesis.Validator, 0, len(validatorHomes))
	summaries := make([]map[string]any, 0, len(validatorHomes))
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
