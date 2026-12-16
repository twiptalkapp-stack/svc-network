// Command svc-node runs and operates an SVC local devnet node.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/twiptalkapp-stack/svc-network/node/internal/branding"
)

const version = "0.1.0"

const usageText = `svc-node - SVC local devnet node (prototype)

This binary only supports the LOCAL DEVNET profile. It refuses to build or run
testnet or mainnet genesis. Devnet tokens have no value.

Usage:
  svc-node <command> [flags]

Commands:
  init            Create a node home, validator key, node key and config.
  genesis build   Assemble a shared genesis from validator homes and keys.
  genesis verify  Validate a genesis document and print its identity.
  genesis hash    Print the SHA-256 of a genesis file.
  config peers    Set p2p persistent_peers and seeds in config.toml.
  keys generate   Generate an account key file (mode 0600, never overwritten).
  keys address    Print the address of a key file.
  tx transfer     Sign and broadcast a transfer.
  tx claim        Sign and broadcast a monthly vesting claim.
  query           Query balance, account, allocation, supply or network.
  start           Start the ABCI app and the CometBFT consensus node.
  abci            Run only the ABCI app server (debugging).
  status          Print node status from the RPC endpoint.
  identity        Print only public node/validator identity for genesis assembly.
  governance      Validate or report disabled governance status (no activation).
  checkpoint      Create, verify, inspect or hash a local trusted checkpoint.
  light           Verify a header chain from a pinned local checkpoint.
  validator-key   Report public validator identity and key custody controls.
  state           Verify or explicitly migrate a persisted app state file.
  signer          Inspect the signing watermark or run the guarded remote signer.
  mainnet         Emit, digest or verify a fail-closed mainnet manifest.
  doctor          Check node home, genesis, keys, config and live health.
  version         Print version.
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		branding.Banner(os.Stdout)
		fmt.Print(usageText)
		return nil
	}
	switch args[0] {
	case "version", "-V", "--version":
		fmt.Printf("svc-node %s (local devnet prototype)\n", version)
		return nil
	case "help", "-h", "--help":
		branding.Banner(os.Stdout)
		fmt.Print(usageText)
		return nil
	case "init":
		return cmdInit(args[1:])
	case "keys":
		return cmdKeys(args[1:])
	case "genesis":
		return cmdGenesis(args[1:])
	case "config":
		return cmdConfig(args[1:])
	case "tx":
		return cmdTx(args[1:])
	case "query":
		return cmdQuery(args[1:])
	case "start":
		return cmdStart(args[1:])
	case "abci":
		return cmdABCI(args[1:])
	case "status":
		return cmdStatus(args[1:])
	case "identity":
		return cmdIdentity(args[1:])
	case "governance":
		return cmdGovernance(args[1:])
	case "checkpoint":
		return cmdCheckpoint(args[1:])
	case "light":
		return cmdLight(args[1:])
	case "validator-key":
		return cmdValidatorKey(args[1:])
	case "state":
		return cmdState(args[1:])
	case "signer":
		return cmdSigner(args[1:])
	case "mainnet":
		return cmdMainnet(args[1:])
	case "doctor":
		return cmdDoctor(args[1:])
	default:
		fmt.Print(usageText)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func printJSON(v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	return fs
}

func parseTime(s string) (time.Time, error) {
	if s == "" {
		return time.Now().UTC().Add(-5 * time.Second).Truncate(time.Second), nil
	}
	return time.Parse(time.RFC3339, s)
}
