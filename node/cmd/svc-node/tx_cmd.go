package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/twiptalkapp-stack/svc-network/node/internal/keys"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
	"github.com/twiptalkapp-stack/svc-network/node/internal/wallet"
)

func cmdTx(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("tx needs a subcommand: transfer, claim, stake-create, delegate, undelegate, unjail or fund-rewards")
	}
	switch args[0] {
	case "transfer":
		return cmdTxSubmit(ledger.TxTransfer, args[1:])
	case "claim":
		return cmdTxSubmit(ledger.TxClaim, args[1:])
	case "stake-create":
		return cmdTxSubmit(ledger.TxCreateValidator, args[1:])
	case "delegate":
		return cmdTxSubmit(ledger.TxDelegate, args[1:])
	case "undelegate":
		return cmdTxSubmit(ledger.TxUndelegate, args[1:])
	case "unjail":
		return cmdTxSubmit(ledger.TxUnjail, args[1:])
	case "fund-rewards":
		return cmdTxSubmit(ledger.TxFundRewards, args[1:])
	default:
		return fmt.Errorf("unknown tx subcommand %q", args[0])
	}
}

// confirmRecipient implements the approved F1-D3 off-chain safeguard for the
// signing path: the address carries no checksum and no network prefix, so the
// full address is printed with its display-only fingerprint and, when the caller
// supplies --expect-to, compared before anything is signed.
func confirmRecipient(to, expectTo, chainID string) error {
	if err := wallet.ValidateAddress(to); err != nil {
		return fmt.Errorf("--to is not a canonical SVC address: %w", err)
	}
	fingerprint, err := wallet.Fingerprint(to)
	if err != nil {
		return err
	}
	if expectTo != "" {
		if err := wallet.ValidateAddress(expectTo); err != nil {
			return fmt.Errorf("--expect-to is not a canonical SVC address: %w", err)
		}
		if expectTo != to {
			expected, err := wallet.Fingerprint(expectTo)
			if err != nil {
				return err
			}
			return fmt.Errorf("refusing to sign: --to %s (fingerprint %s) does not match --expect-to %s (fingerprint %s)",
				to, fingerprint, expectTo, expected)
		}
	}
	fmt.Fprintf(os.Stderr, "destination %s\nfingerprint %s (display only, never part of the address)\nchain-id %s (the address does not encode the network)\n",
		to, fingerprint, chainID)
	return nil
}

// confirmValidator derives the consensus address from --validator-pubkey and
// prints it with the rest of the registration before anything is signed. A
// consensus address is 40 hex characters with no checksum, so an operator
// copying one from a chat message has no way to notice a typo.
func confirmValidator(pubKeyB64, expect, moniker string, commissionBps uint32, amount, chainID string) error {
	cons, err := ledger.ConsensusAddressFromB64(pubKeyB64)
	if err != nil {
		return fmt.Errorf("--validator-pubkey: %w", err)
	}
	if expect != "" {
		want := strings.ToUpper(strings.TrimSpace(expect))
		if !ledger.ValidConsensusAddress(want) {
			return fmt.Errorf("--expect-validator is not a 40-character consensus address: %q", expect)
		}
		if want != cons {
			return fmt.Errorf("refusing to sign: validator %s does not match --expect-validator %s", cons, want)
		}
	}
	fmt.Fprintf(os.Stderr, "validator %s\nmoniker %s\ncommission %d bps\nself bond %s\nchain-id %s (the address does not encode the network)\n",
		cons, moniker, commissionBps, amount, chainID)
	return nil
}

// confirmConsensusAddress validates a --validator argument for the staking
// commands that name an already registered validator, prints it, and returns the
// upper-case form the transaction carries.
func confirmConsensusAddress(validator, expect, chainID string) (string, error) {
	v := strings.ToUpper(strings.TrimSpace(validator))
	if !ledger.ValidConsensusAddress(v) {
		return "", fmt.Errorf("--validator is not a 40-character consensus address: %q", validator)
	}
	if expect != "" {
		want := strings.ToUpper(strings.TrimSpace(expect))
		if !ledger.ValidConsensusAddress(want) {
			return "", fmt.Errorf("--expect-validator is not a 40-character consensus address: %q", expect)
		}
		if want != v {
			return "", fmt.Errorf("refusing to sign: --validator %s does not match --expect-validator %s", v, want)
		}
	}
	fmt.Fprintf(os.Stderr, "validator %s\nchain-id %s (the address does not encode the network)\n", v, chainID)
	return v, nil
}

func cmdTxSubmit(kind string, args []string) error {
	fs := newFlagSet("tx " + kind)
	keyPath := fs.String("key", "", "signing key file (required)")
	chainID := fs.String("chain-id", "svc-local-devnet-1", "chain ID")
	to := fs.String("to", "", "recipient SVC address (transfer/claim only)")
	expectTo := fs.String("expect-to", "", "the full recipient address verified out of band; a mismatch refuses to sign (transfer/claim only)")
	expectValidator := fs.String("expect-validator", "", "the validator address verified out of band; a mismatch refuses to sign (staking only)")
	amount := fs.String("amount", "", "amount in base units (asvc, 1 SVC = 100000000)")
	rpcURL := fs.String("rpc", "tcp://127.0.0.1:27657", "RPC endpoint")
	memo := fs.String("memo", "", "optional memo (max 256 bytes)")
	fee := fs.String("fee", "0", "fee in base units (network policy; devnet requires 0)")
	nonce := fs.Uint64("nonce", 0, "account nonce (default: query the node)")
	dryRun := fs.Bool("dry-run", false, "print the signed transaction without broadcasting")
	validatorPubKey := fs.String("validator-pubkey", "", "consensus ed25519 public key, base64 (stake-create only)")
	consensusKeyPath := fs.String("consensus-key", "", "consensus ed25519 key file used to prove possession (stake-create only)")
	validator := fs.String("validator", "", "validator consensus address, uppercase hex (delegate/undelegate/unjail)")
	moniker := fs.String("moniker", "", "validator moniker (stake-create only)")
	commissionBps := fs.Uint("commission-bps", 0, "validator commission in basis points (stake-create only)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *keyPath == "" {
		return fmt.Errorf("--key is required")
	}
	switch kind {
	case ledger.TxTransfer, ledger.TxClaim:
		if *to == "" || *amount == "" {
			return fmt.Errorf("--to and --amount are required")
		}
		if err := confirmRecipient(*to, *expectTo, *chainID); err != nil {
			return err
		}
	case ledger.TxCreateValidator:
		if *validatorPubKey == "" || *consensusKeyPath == "" || *moniker == "" || *amount == "" {
			return fmt.Errorf("--validator-pubkey, --consensus-key, --moniker and --amount are required")
		}
		if err := confirmValidator(*validatorPubKey, *expectValidator, *moniker, uint32(*commissionBps), *amount, *chainID); err != nil {
			return err
		}
	case ledger.TxDelegate, ledger.TxUndelegate:
		if *validator == "" || *amount == "" {
			return fmt.Errorf("--validator and --amount are required")
		}
		v, err := confirmConsensusAddress(*validator, *expectValidator, *chainID)
		if err != nil {
			return err
		}
		*validator = v
	case ledger.TxUnjail:
		if *validator == "" {
			return fmt.Errorf("--validator is required")
		}
		*amount = "0"
		v, err := confirmConsensusAddress(*validator, *expectValidator, *chainID)
		if err != nil {
			return err
		}
		*validator = v
	case ledger.TxFundRewards:
		if *amount == "" {
			return fmt.Errorf("--amount is required")
		}
	}
	if *commissionBps > 10000 {
		return fmt.Errorf("--commission-bps must be at most 10000")
	}
	nonceSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "nonce" {
			nonceSet = true
		}
	})
	kf, err := keys.Load(*keyPath)
	if err != nil {
		return err
	}
	client := newRPC(*rpcURL)
	// A dry run with an explicit nonce signs offline, so there is no endpoint
	// to confirm; every other path confirms before signing.
	if !nonceSet || !*dryRun {
		remote, err := client.chainID()
		if err != nil {
			return fmt.Errorf("confirm endpoint chain id: %w", err)
		}
		if remote != *chainID {
			return fmt.Errorf("refusing to sign: --chain-id %q does not match endpoint chain %q", *chainID, remote)
		}
	}
	n := *nonce
	if !nonceSet {
		acc, err := client.queryJSON("/account", []byte(kf.Address))
		if err != nil {
			return fmt.Errorf("query nonce: %w", err)
		}
		if v, ok := acc["nonce"].(float64); ok {
			n = uint64(v)
		}
	}
	tx := &ledger.Tx{
		Type:            kind,
		ChainID:         *chainID,
		Sender:          kf.Address,
		PubKey:          kf.PublicKey,
		Nonce:           n,
		To:              *to,
		Amount:          *amount,
		Fee:             *fee,
		Memo:            *memo,
		ValidatorPubKey: *validatorPubKey,
		Validator:       strings.ToUpper(*validator),
		Moniker:         *moniker,
		CommissionBps:   uint32(*commissionBps),
	}
	if kind == ledger.TxCreateValidator {
		cpriv, err := keys.LoadConsensus(*consensusKeyPath)
		if err != nil {
			return fmt.Errorf("load consensus key: %w", err)
		}
		if err := ledger.SignConsensusRegistration(tx, cpriv); err != nil {
			return err
		}
	}
	priv, err := kf.Private()
	if err != nil {
		return err
	}
	signed, err := ledger.SignTx(tx, priv)
	if err != nil {
		return err
	}
	raw, err := ledger.EncodeSignedTx(signed)
	if err != nil {
		return err
	}
	if *dryRun {
		return printJSON(map[string]any{
			"tx":       signed,
			"tx_hex":   "0x" + hex.EncodeToString(raw),
			"address":  kf.Address,
			"nonce":    n,
			"chain_id": *chainID,
		})
	}
	res, err := client.broadcastCommit(raw)
	if err != nil {
		return err
	}
	out := map[string]any{
		"hash":       res.Hash,
		"height":     res.Height,
		"check_code": res.CheckTx.Code,
		"code":       res.TxResult.Code,
		"log":        res.TxResult.Log,
		"sender":     kf.Address,
		"nonce":      n,
		"chain_id":   *chainID,
	}
	if err := printJSON(out); err != nil {
		return err
	}
	if res.CheckTx.Code != 0 {
		return fmt.Errorf("transaction rejected by CheckTx: code %d: %s", res.CheckTx.Code, res.CheckTx.Log)
	}
	if res.TxResult.Code != 0 {
		return fmt.Errorf("transaction rejected during execution: code %d: %s", res.TxResult.Code, res.TxResult.Log)
	}
	return nil
}
