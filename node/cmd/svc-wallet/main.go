// Command svc-wallet manages a local SVC account address and encrypted
// keystore. It never contacts a network and never prints private key material.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"golang.org/x/term"

	"github.com/twiptalkapp-stack/svc-network/node/internal/genesis"
	"github.com/twiptalkapp-stack/svc-network/node/internal/keys"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
	"github.com/twiptalkapp-stack/svc-network/node/internal/wallet"
)

const version = "0.1.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "svc-wallet:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("need a subcommand: create, inspect, status, address, derive, validate-address, allocation-preflight, import, backup, restore, verify")
	}
	switch args[0] {
	case "create":
		return cmdCreate(args[1:])
	case "inspect":
		return cmdInspect(args[1:])
	case "status":
		return cmdStatus(args[1:])
	case "address":
		return cmdAddress(args[1:])
	case "derive":
		return cmdDerive(args[1:])
	case "validate-address":
		return cmdValidateAddress(args[1:])
	case "allocation-preflight":
		return cmdAllocationPreflight(args[1:])
	case "import":
		return cmdImport(args[1:])
	case "backup", "restore":
		return cmdBackup(args[0], args[1:])
	case "verify":
		return cmdVerify(args[1:])
	case "version", "--version", "-version":
		fmt.Println(version)
		return nil
	case "help", "--help", "-h":
		printHelp()
		return nil
	default:
		return fmt.Errorf("unknown subcommand %q", args[0])
	}
}

func printHelp() {
	fmt.Print(`svc-wallet - local SVC wallet address and encrypted keystore

  create   --out FILE --chain-id ID [--network testnet]
  inspect  --key FILE
  status   --key FILE [--network testnet] [--chain-id ID]
  address  --key FILE [--network testnet] [--chain-id ID]
  derive   --public-key BASE64
  validate-address --address ADDR [--expect ADDR]
  allocation-preflight --treasury-public-key BASE64 --founder-public-key BASE64
                       --founders-public-key BASE64 --participation-public-key BASE64
                       [--expect-treasury-address ADDR] [--expect-founder-address ADDR]
                       [--expect-founders-address ADDR] [--expect-participation-address ADDR]
  import   --key LEGACY_FILE --out FILE --chain-id ID [--network testnet]
  backup   --key FILE --out FILE
  restore  --key FILE --out FILE
  verify   --key FILE [--network testnet] [--chain-id ID]

The canonical address is "svc" + lowercase hex of
SHA-256(ed25519 public key)[:20]. Addresses are protocol-level and
network-independent; the encrypted keystore is bound to a network and chain ID.
derive and allocation-preflight accept only public keys; they never create a
keystore, private key, genesis or network authorization. Every address output
carries a display-only fingerprint and a network banner; --expect and
--expect-*-address compare the full address and fail closed on a mismatch. Mainnet is fail-closed
and cannot be created by this build. The passphrase is read from
SVC_WALLET_PASSPHRASE when set, otherwise prompted on a terminal. Never pass a
passphrase on the command line.
`)
}

func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet("svc-wallet "+name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	return fs
}

func cmdCreate(args []string) error {
	fs := newFlagSet("create")
	out := fs.String("out", "", "output keystore file (required)")
	network := fs.String("network", wallet.NetworkTestnet, "network (testnet)")
	chainID := fs.String("chain-id", "", "chain ID to bind the keystore to (required)")
	passEnv := fs.String("passphrase-env", "SVC_WALLET_PASSPHRASE", "environment variable holding the passphrase")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" || *chainID == "" {
		return fmt.Errorf("--out and --chain-id are required")
	}
	n, err := wallet.ParseNetwork(*network)
	if err != nil {
		return err
	}
	pass, err := readPassphrase(*passEnv, true)
	if err != nil {
		return err
	}
	k, err := wallet.Create(n, *chainID, pass)
	if err != nil {
		return err
	}
	if err := wallet.SaveNew(*out, k); err != nil {
		return err
	}
	return printJSON(k.PublicInfo())
}

func cmdInspect(args []string) error {
	fs := newFlagSet("inspect")
	key := fs.String("key", "", "keystore file (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *key == "" {
		return fmt.Errorf("--key is required")
	}
	k, err := wallet.Load(*key)
	if err != nil {
		return err
	}
	return printJSON(k.PublicInfo())
}

func cmdStatus(args []string) error {
	fs := newFlagSet("status")
	key := fs.String("key", "", "keystore file (required)")
	network := fs.String("network", "", "expected network (optional)")
	chainID := fs.String("chain-id", "", "expected chain ID (optional)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *key == "" {
		return fmt.Errorf("--key is required")
	}
	var n wallet.Network
	var err error
	if *network != "" {
		n, err = wallet.ParseNetwork(*network)
		if err != nil {
			return err
		}
	}
	return printJSON(wallet.Inspect(*key, n, *chainID))
}

func cmdAddress(args []string) error {
	fs := newFlagSet("address")
	key := fs.String("key", "", "keystore file (required)")
	network := fs.String("network", "", "expected network (optional)")
	chainID := fs.String("chain-id", "", "expected chain ID (optional)")
	passEnv := fs.String("passphrase-env", "SVC_WALLET_PASSPHRASE", "environment variable holding the passphrase")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *key == "" {
		return fmt.Errorf("--key is required")
	}
	k, err := wallet.Load(*key)
	if err != nil {
		return err
	}
	var n wallet.Network
	if *network != "" {
		n, err = wallet.ParseNetwork(*network)
		if err != nil {
			return err
		}
	}
	pass, err := readPassphrase(*passEnv, false)
	if err != nil {
		return err
	}
	if _, err := k.Decrypt(pass, n, *chainID); err != nil {
		return err
	}
	return printJSON(map[string]string{
		"address": k.Address, "public_key": k.PublicKey,
		"network": k.Network, "chain_id": k.ChainID,
		"network_banner": networkBanner(k.Network, k.ChainID),
	})
}

func cmdDerive(args []string) error {
	fs := newFlagSet("derive")
	publicKey := fs.String("public-key", "", "base64 ed25519 public key (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *publicKey == "" {
		return fmt.Errorf("--public-key is required")
	}
	address, err := wallet.DeriveAddress(*publicKey)
	if err != nil {
		return err
	}
	fingerprint, err := wallet.Fingerprint(address)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{
		"address":             address,
		"public_key":          *publicKey,
		"fingerprint":         fingerprint,
		"fingerprint_note":    "display-only fingerprint; never part of the address and never validated",
		"network_independent": true,
		"network_banner":      networkBanner("", ""),
		"note":                "address derivation only; no keystore, private key, chain ID binding or network authorization",
	})
}

func cmdValidateAddress(args []string) error {
	fs := newFlagSet("validate-address")
	address := fs.String("address", "", "SVC address (required)")
	expect := fs.String("expect", "", "expected full address; a mismatch fails closed (optional)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *address == "" {
		return fmt.Errorf("--address is required")
	}
	if err := wallet.ValidateAddress(*address); err != nil {
		return err
	}
	fingerprint, err := wallet.Fingerprint(*address)
	if err != nil {
		return err
	}
	result := map[string]any{
		"address":     *address,
		"fingerprint": fingerprint,
		"valid":       true,
		"note":        "shape-only validation; the address format has no checksum or network prefix; compare the full address and fingerprint out of band",
	}
	if *expect != "" {
		if err := wallet.ValidateAddress(*expect); err != nil {
			return fmt.Errorf("--expect address is not canonical: %w", err)
		}
		if *expect != *address {
			expectedFingerprint, err := wallet.Fingerprint(*expect)
			if err != nil {
				return err
			}
			return fmt.Errorf("address mismatch: got %s (fingerprint %s), expected %s (fingerprint %s)",
				*address, fingerprint, *expect, expectedFingerprint)
		}
		result["matches_expected"] = true
	}
	return printJSON(result)
}

type allocationPreflightEntry struct {
	ID          string `json:"id"`
	Address     string `json:"address"`
	Fingerprint string `json:"fingerprint"`
	PublicKey   string `json:"public_key"`
	Total       string `json:"total"`
	Kind        string `json:"kind"`
	Tranches    uint64 `json:"tranches"`
}

func cmdAllocationPreflight(args []string) error {
	fs := newFlagSet("allocation-preflight")
	treasury := fs.String("treasury-public-key", "", "base64 ed25519 public key for the treasury allocation (required)")
	founder := fs.String("founder-public-key", "", "base64 ed25519 public key for the founder allocation (required)")
	founders := fs.String("founders-public-key", "", "base64 ed25519 public key for the other-founders allocation (required)")
	participation := fs.String("participation-public-key", "", "base64 ed25519 public key for the participation allocation (required)")
	expectTreasury := fs.String("expect-treasury-address", "", "expected full treasury address; a mismatch fails closed (optional)")
	expectFounder := fs.String("expect-founder-address", "", "expected full founder address; a mismatch fails closed (optional)")
	expectFounders := fs.String("expect-founders-address", "", "expected full other-founders address; a mismatch fails closed (optional)")
	expectParticipation := fs.String("expect-participation-address", "", "expected full participation address; a mismatch fails closed (optional)")
	genesisPath := fs.String("genesis", "", "genesis file whose allocation allowlist must match the derived addresses (optional)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	expected := map[string]string{
		"treasury":      *expectTreasury,
		"founder":       *expectFounder,
		"founders":      *expectFounders,
		"participation": *expectParticipation,
	}
	inputs := map[string]string{
		"treasury":      *treasury,
		"founder":       *founder,
		"founders":      *founders,
		"participation": *participation,
	}
	specs := map[string]struct {
		total    string
		kind     string
		tranches uint64
	}{
		"treasury":      {ledger.TreasuryTotal, ledger.KindLiquid, 0},
		"founder":       {ledger.FounderTotal, ledger.KindVesting, ledger.FounderTranches},
		"founders":      {ledger.FoundersTotal, ledger.KindVesting, ledger.FoundersTranches},
		"participation": {ledger.ParticipationTotal, ledger.KindLocked, 0},
	}
	order := []string{"treasury", "founder", "founders", "participation"}
	allocs := make([]ledger.GenesisAllocation, 0, len(order))
	entries := make([]allocationPreflightEntry, 0, len(order))
	for _, id := range order {
		if inputs[id] == "" {
			return fmt.Errorf("--%s-public-key is required", id)
		}
		address, err := wallet.DeriveAddress(inputs[id])
		if err != nil {
			return fmt.Errorf("%s public key: %w", id, err)
		}
		fingerprint, err := wallet.Fingerprint(address)
		if err != nil {
			return fmt.Errorf("%s address: %w", id, err)
		}
		if want := expected[id]; want != "" {
			if err := wallet.ValidateAddress(want); err != nil {
				return fmt.Errorf("expected %s address is not canonical: %w", id, err)
			}
			if want != address {
				wantFingerprint, err := wallet.Fingerprint(want)
				if err != nil {
					return err
				}
				return fmt.Errorf("%s address mismatch: derived %s (fingerprint %s), expected %s (fingerprint %s)",
					id, address, fingerprint, want, wantFingerprint)
			}
		}
		spec := specs[id]
		alloc := ledger.GenesisAllocation{
			ID: id, Address: address, Total: spec.total, Kind: spec.kind, Tranches: spec.tranches,
		}
		if spec.kind == ledger.KindVesting {
			// A synthetic timestamp lets the existing validator check the
			// vesting shape without creating or approving a genesis.
			alloc.IntervalSeconds = ledger.MonthSeconds
			alloc.StartTime = 1
		}
		allocs = append(allocs, alloc)
		entries = append(entries, allocationPreflightEntry{
			ID: id, Address: address, Fingerprint: fingerprint, PublicKey: inputs[id],
			Total: spec.total, Kind: spec.kind, Tranches: spec.tranches,
		})
	}
	if err := ledger.ValidateAllocationSet(allocs, 1, ledger.MonthSeconds); err != nil {
		return fmt.Errorf("allocation preflight failed: %w", err)
	}
	out := map[string]any{
		"status":              "ok",
		"dry_run":             true,
		"network_independent": true,
		"network_banner":      networkBanner("", ""),
		"fingerprint_note":    "display-only fingerprints; never part of an address and never validated; compare full addresses and fingerprints out of band",
		"allocations":         entries,
		"sum":                 ledger.MaxSupply,
		"allocation_digest":   ledger.AllocationSetDigest(allocs),
		"digest_note":         "compare this digest between two independent operators; it covers the derived addresses and shapes, not the correctness of the public keys",
		"validation_note":     "ledger.ValidateAllocationSet passed with a synthetic genesis time; no genesis file, key, signature or network authorization was created",
	}
	if *genesisPath != "" {
		binding, err := bindAllocationGenesis(*genesisPath, allocs)
		if err != nil {
			return err
		}
		out["genesis_binding"] = binding
	}
	return printJSON(out)
}

// bindAllocationGenesis compares the derived allocation set with the allowlist
// the genesis document will actually fund. Two independent derivations that
// agree with each other are not evidence the addresses are right; agreeing with
// the genesis allowlist is what binds the manifest and the genesis.
func bindAllocationGenesis(path string, allocs []ledger.GenesisAllocation) (map[string]any, error) {
	doc, err := genesis.Load(path)
	if err != nil {
		return nil, fmt.Errorf("genesis binding: %w", err)
	}
	if err := genesis.Validate(doc); err != nil {
		return nil, fmt.Errorf("genesis binding: genesis %s is not valid: %w", path, err)
	}
	gs, err := genesis.AppState(doc)
	if err != nil {
		return nil, fmt.Errorf("genesis binding: %w", err)
	}
	byID := make(map[string]ledger.GenesisAllocation, len(gs.Allocations))
	for _, a := range gs.Allocations {
		byID[a.ID] = a
	}
	for _, want := range allocs {
		got, ok := byID[want.ID]
		if !ok {
			return nil, fmt.Errorf("genesis binding: %s allocation is missing from genesis %s", want.ID, path)
		}
		if got.Address != want.Address {
			gotFingerprint, _ := wallet.Fingerprint(got.Address)
			wantFingerprint, _ := wallet.Fingerprint(want.Address)
			return nil, fmt.Errorf("genesis binding: %s address mismatch: genesis %s (fingerprint %s), derived %s (fingerprint %s)",
				want.ID, got.Address, gotFingerprint, want.Address, wantFingerprint)
		}
		if got.Total != want.Total || got.Kind != want.Kind || got.Tranches != want.Tranches {
			return nil, fmt.Errorf("genesis binding: %s allocation shape mismatch: genesis total=%s kind=%s tranches=%d, derived total=%s kind=%s tranches=%d",
				want.ID, got.Total, got.Kind, got.Tranches, want.Total, want.Kind, want.Tranches)
		}
	}
	if len(gs.Allocations) != len(allocs) {
		derived := make(map[string]struct{}, len(allocs))
		for _, want := range allocs {
			derived[want.ID] = struct{}{}
		}
		var unexpected []string
		for _, a := range gs.Allocations {
			if _, ok := derived[a.ID]; !ok {
				unexpected = append(unexpected, a.ID)
			}
		}
		return nil, fmt.Errorf("genesis binding: genesis %s funds %d allocations, the preflight derives %d (unexpected: %v)",
			path, len(gs.Allocations), len(allocs), unexpected)
	}
	sum, err := genesis.FileSHA256(path)
	if err != nil {
		return nil, fmt.Errorf("genesis binding: %w", err)
	}
	return map[string]any{
		"file":                path,
		"sha256":              sum,
		"chain_id":            doc.ChainID,
		"network_id":          gs.NetworkID,
		"profile":             gs.Profile,
		"matched_allocations": len(allocs),
		"note":                "the genesis allowlist matches the derived addresses; this does not approve the genesis, its identity or any production use",
	}, nil
}

func cmdImport(args []string) error {
	fs := newFlagSet("import")
	key := fs.String("key", "", "legacy SVC key file (required)")
	out := fs.String("out", "", "output encrypted keystore (required)")
	network := fs.String("network", wallet.NetworkTestnet, "network (testnet)")
	chainID := fs.String("chain-id", "", "chain ID to bind the keystore to (required)")
	passEnv := fs.String("passphrase-env", "SVC_WALLET_PASSPHRASE", "environment variable holding the passphrase")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *key == "" || *out == "" || *chainID == "" {
		return fmt.Errorf("--key, --out and --chain-id are required")
	}
	n, err := wallet.ParseNetwork(*network)
	if err != nil {
		return err
	}
	legacy, err := keys.Load(*key)
	if err != nil {
		return err
	}
	priv, err := legacy.Private()
	if err != nil {
		return err
	}
	pass, err := readPassphrase(*passEnv, true)
	if err != nil {
		return err
	}
	k, err := wallet.FromPrivateKey(priv, n, *chainID, pass)
	if err != nil {
		return err
	}
	if err := wallet.SaveNew(*out, k); err != nil {
		return err
	}
	return printJSON(k.PublicInfo())
}

func cmdBackup(name string, args []string) error {
	fs := newFlagSet(name)
	key := fs.String("key", "", "source keystore (required)")
	out := fs.String("out", "", "destination file (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *key == "" || *out == "" {
		return fmt.Errorf("--key and --out are required")
	}
	if err := wallet.CopyEncrypted(*key, *out); err != nil {
		return err
	}
	k, err := wallet.Load(*out)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{
		"status": "ok", "operation": name, "destination": *out,
		"public": k.PublicInfo(),
	})
}

func cmdVerify(args []string) error {
	fs := newFlagSet("verify")
	key := fs.String("key", "", "keystore file (required)")
	network := fs.String("network", "", "expected network (optional)")
	chainID := fs.String("chain-id", "", "expected chain ID (optional)")
	passEnv := fs.String("passphrase-env", "SVC_WALLET_PASSPHRASE", "environment variable holding the passphrase")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *key == "" {
		return fmt.Errorf("--key is required")
	}
	k, err := wallet.Load(*key)
	if err != nil {
		return err
	}
	var n wallet.Network
	if *network != "" {
		n, err = wallet.ParseNetwork(*network)
		if err != nil {
			return err
		}
	}
	decrypted := false
	if pass := os.Getenv(*passEnv); pass != "" {
		if _, err := k.Decrypt([]byte(pass), n, *chainID); err != nil {
			return err
		}
		decrypted = true
	} else if *chainID != "" && k.ChainID != *chainID {
		return fmt.Errorf("keystore chain_id %q does not match requested %q", k.ChainID, *chainID)
	} else if n != "" && k.Network != string(n) {
		return fmt.Errorf("keystore network %q does not match requested %q", k.Network, n)
	}
	return printJSON(map[string]any{
		"status": "ok", "public": k.PublicInfo(), "decrypted": decrypted,
		"network_banner": networkBanner(k.Network, k.ChainID),
	})
}

// networkBanner renders the active-network line that every address output
// carries. The address format encodes no network, so the banner states the
// network explicitly or states that none is bound.
func networkBanner(network, chainID string) string {
	if network == "" && chainID == "" {
		return "no network bound: the address format is network-independent; confirm the active network and chain ID separately before sending"
	}
	return fmt.Sprintf("active network %s, chain ID %s: confirm this is the intended network before sending", network, chainID)
}

func readPassphrase(envName string, confirm bool) ([]byte, error) {
	if envName != "" {
		if v := os.Getenv(envName); v != "" {
			return []byte(v), nil
		}
	}
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return nil, fmt.Errorf("no passphrase available: set %s or run on a terminal", envName)
	}
	fmt.Fprint(os.Stderr, "Passphrase: ")
	first, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return nil, err
	}
	if !confirm {
		return first, nil
	}
	fmt.Fprint(os.Stderr, "Confirm passphrase: ")
	second, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(first, second) {
		return nil, fmt.Errorf("passphrases do not match")
	}
	return first, nil
}

func printJSON(v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Println(string(b))
	return err
}
