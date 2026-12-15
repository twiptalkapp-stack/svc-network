// Package app implements the SVC ABCI application: a deterministic ledger for
// the approved supply schedule, signed transfers, and monthly vesting claims.
// It is driven by a BFT consensus engine and contains no consensus logic.
package app

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"sort"
	"strings"
	"sync"

	abcitypes "github.com/cometbft/cometbft/abci/types"
	cmtprotocrypto "github.com/cometbft/cometbft/proto/tendermint/crypto"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

const (
	Version    = "0.1.0"
	AppVersion = 1
	Codespace  = "svc"
)

type App struct {
	abcitypes.BaseApplication

	mu        sync.Mutex
	statePath string
	state     *ledger.State
	appHash   []byte
}

// New loads the last committed state if it exists. A missing file is not an
// error: the chain has not been initialised yet.
func New(statePath string) (*App, error) {
	a := &App{statePath: statePath}
	if _, err := os.Stat(statePath); err == nil {
		st, err := ledger.LoadState(statePath)
		if err != nil {
			return nil, fmt.Errorf("load app state: %w", err)
		}
		a.state = st
		h, err := st.Hash()
		if err != nil {
			return nil, err
		}
		a.appHash = h
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return a, nil
}

func (a *App) Info(context.Context, *abcitypes.RequestInfo) (*abcitypes.ResponseInfo, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var height int64
	data, _ := json.Marshal(map[string]any{"app": "svc-abci", "version": Version})
	if a.state != nil {
		height = a.state.Height
	}
	return &abcitypes.ResponseInfo{
		Data:             string(data),
		Version:          Version,
		AppVersion:       AppVersion,
		LastBlockHeight:  height,
		LastBlockAppHash: a.appHash,
	}, nil
}

func (a *App) InitChain(_ context.Context, req *abcitypes.RequestInitChain) (*abcitypes.ResponseInitChain, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state != nil && a.state.Height > 0 {
		return nil, fmt.Errorf("chain already initialised at height %d", a.state.Height)
	}
	var gs ledger.GenesisState
	dec := json.NewDecoder(bytes.NewReader(req.AppStateBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&gs); err != nil {
		return nil, fmt.Errorf("decode app_state: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("decode app_state: unexpected trailing data")
	}
	if req.InitialHeight != 1 {
		return nil, fmt.Errorf("init_chain initial_height must be 1, got %d", req.InitialHeight)
	}
	if gs.ChainID != req.ChainId {
		return nil, fmt.Errorf("app_state chain_id %q does not match genesis chain_id %q", gs.ChainID, req.ChainId)
	}
	if gs.GenesisTime != req.Time.Unix() {
		return nil, fmt.Errorf("app_state genesis_time %d does not match init_chain time %d", gs.GenesisTime, req.Time.Unix())
	}
	if err := validateInitChainValidators(&gs, req.Validators); err != nil {
		return nil, err
	}
	st, err := ledger.NewState(&gs)
	if err != nil {
		return nil, fmt.Errorf("reject genesis: %w", err)
	}
	h, err := st.Hash()
	if err != nil {
		return nil, err
	}
	a.state = st
	a.appHash = h
	if err := st.Save(a.statePath); err != nil {
		return nil, fmt.Errorf("persist initial state: %w", err)
	}
	return &abcitypes.ResponseInitChain{AppHash: h}, nil
}

// validateInitChainValidators binds the consensus validator set supplied by the
// consensus engine to the staking genesis. When staking is disabled the
// app_state carries no validator set to compare against.
func validateInitChainValidators(gs *ledger.GenesisState, updates []abcitypes.ValidatorUpdate) error {
	expected, err := ledger.GenesisConsensusPowers(gs)
	if err != nil {
		return fmt.Errorf("app_state staking genesis: %w", err)
	}
	if expected == nil {
		return nil
	}
	if len(updates) != len(expected) {
		return fmt.Errorf("init_chain has %d validators but app_state staking genesis defines %d", len(updates), len(expected))
	}
	seen := make(map[string]bool, len(updates))
	for _, u := range updates {
		key, ok := u.PubKey.Sum.(*cmtprotocrypto.PublicKey_Ed25519)
		if !ok || len(key.Ed25519) != ed25519.PublicKeySize {
			return fmt.Errorf("init_chain validator has an unsupported or invalid consensus public key")
		}
		addr := ledger.ConsensusAddress(ed25519.PublicKey(key.Ed25519))
		want, ok := expected[addr]
		if !ok {
			return fmt.Errorf("init_chain validator %s is not in app_state staking genesis", addr)
		}
		if seen[addr] {
			return fmt.Errorf("init_chain validator %s is duplicated", addr)
		}
		seen[addr] = true
		if u.Power != want {
			return fmt.Errorf("init_chain validator %s power %d does not match app_state staking power %d", addr, u.Power, want)
		}
	}
	for addr := range expected {
		if !seen[addr] {
			return fmt.Errorf("init_chain is missing app_state staking validator %s", addr)
		}
	}
	return nil
}

func (a *App) CheckTx(_ context.Context, req *abcitypes.RequestCheckTx) (*abcitypes.ResponseCheckTx, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state == nil {
		return &abcitypes.ResponseCheckTx{Code: ledger.CodeState, Codespace: Codespace, Log: "application is not initialised"}, nil
	}
	if len(req.Tx) > ledger.MaxTxBytes {
		return &abcitypes.ResponseCheckTx{Code: ledger.CodeInvalidFormat, Codespace: Codespace, Log: fmt.Sprintf("transaction is %d bytes, limit is %d", len(req.Tx), ledger.MaxTxBytes)}, nil
	}
	tx, err := ledger.DecodeSignedTx(req.Tx)
	if err != nil {
		return &abcitypes.ResponseCheckTx{Code: ledger.CodeInvalidFormat, Codespace: Codespace, Log: err.Error()}, nil
	}
	res := a.state.CheckTx(tx, a.state.LastBlockTime)
	return &abcitypes.ResponseCheckTx{Code: res.Code, Codespace: Codespace, Log: res.Log}, nil
}

func (a *App) FinalizeBlock(_ context.Context, req *abcitypes.RequestFinalizeBlock) (*abcitypes.ResponseFinalizeBlock, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state == nil {
		return nil, fmt.Errorf("application is not initialised")
	}
	if req.Height <= a.state.Height {
		return nil, fmt.Errorf("block height %d is not after committed height %d", req.Height, a.state.Height)
	}
	blockTime := req.Time.Unix()
	if blockTime < a.state.LastBlockTime {
		return nil, fmt.Errorf("block time %d is before last block time %d", blockTime, a.state.LastBlockTime)
	}
	a.state.Height = req.Height
	a.state.LastBlockTime = blockTime

	blockEvents := make([]abcitypes.Event, 0)
	if a.state.StakingEnabled() {
		blockEvents = append(blockEvents, toEvents(a.state.ProcessDowntime(req.Height, signedValidators(req.DecidedLastCommit), blockTime))...)
		blockEvents = append(blockEvents, toEvents(a.state.ProcessMisbehavior(evidenceFrom(req.Misbehavior), req.Height, blockTime))...)
	}

	results := make([]*abcitypes.ExecTxResult, len(req.Txs))
	for i, raw := range req.Txs {
		if len(raw) > ledger.MaxTxBytes {
			results[i] = &abcitypes.ExecTxResult{Code: ledger.CodeInvalidFormat, Codespace: Codespace, Log: fmt.Sprintf("transaction is %d bytes, limit is %d", len(raw), ledger.MaxTxBytes)}
			continue
		}
		tx, err := ledger.DecodeSignedTx(raw)
		if err != nil {
			results[i] = &abcitypes.ExecTxResult{Code: ledger.CodeInvalidFormat, Codespace: Codespace, Log: err.Error()}
			continue
		}
		res, err := a.state.Execute(tx, blockTime)
		if err != nil {
			return nil, err
		}
		results[i] = toExecResult(res)
	}

	var updates []abcitypes.ValidatorUpdate
	if a.state.StakingEnabled() {
		stakingUpdates, endEvents := a.state.EndBlockStaking(req.Height, blockTime)
		u, err := validatorUpdates(stakingUpdates)
		if err != nil {
			return nil, err
		}
		updates = u
		blockEvents = append(blockEvents, toEvents(endEvents)...)
	}
	if a.state.GovernanceEnabled() {
		govEvents, err := a.state.EndBlockGovernance(req.Height)
		if err != nil {
			return nil, fmt.Errorf("governance end block: %w", err)
		}
		blockEvents = append(blockEvents, toEvents(govEvents)...)
	}
	if err := a.state.CheckCommittedInvariants(); err != nil {
		return nil, fmt.Errorf("state invariant violation: %w", err)
	}
	h, err := a.state.Hash()
	if err != nil {
		return nil, err
	}
	a.appHash = h
	return &abcitypes.ResponseFinalizeBlock{TxResults: results, AppHash: h, ValidatorUpdates: updates, Events: blockEvents}, nil
}

func signedValidators(commit abcitypes.CommitInfo) map[string]bool {
	signed := make(map[string]bool, len(commit.Votes))
	for _, v := range commit.Votes {
		addr := strings.ToUpper(hex.EncodeToString(v.Validator.Address))
		signed[addr] = v.BlockIdFlag == cmtproto.BlockIDFlagCommit
	}
	return signed
}

func evidenceFrom(items []abcitypes.Misbehavior) []ledger.Evidence {
	out := make([]ledger.Evidence, 0, len(items))
	for _, m := range items {
		var kind string
		switch m.Type {
		case abcitypes.MisbehaviorType_DUPLICATE_VOTE:
			kind = ledger.EvidenceDuplicateVote
		default:
			continue
		}
		out = append(out, ledger.Evidence{
			Type:             kind,
			Height:           m.Height,
			Time:             m.Time.Unix(),
			ConsensusAddress: strings.ToUpper(hex.EncodeToString(m.Validator.Address)),
		})
	}
	return out
}

func validatorUpdates(updates []ledger.StakingValidatorUpdate) ([]abcitypes.ValidatorUpdate, error) {
	out := make([]abcitypes.ValidatorUpdate, 0, len(updates))
	for _, u := range updates {
		raw, err := decodeBase64(u.ConsensusPubKey)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("validator update has invalid consensus pubkey")
		}
		out = append(out, abcitypes.ValidatorUpdate{
			PubKey: cmtprotocrypto.PublicKey{
				Sum: &cmtprotocrypto.PublicKey_Ed25519{Ed25519: raw},
			},
			Power: u.Power,
		})
	}
	return out, nil
}

func toEvents(events []ledger.Event) []abcitypes.Event {
	out := make([]abcitypes.Event, 0, len(events))
	for _, ev := range events {
		e := abcitypes.Event{Type: ev.Type}
		for _, kv := range ev.Attributes {
			e.Attributes = append(e.Attributes, abcitypes.EventAttribute{Key: kv[0], Value: kv[1], Index: true})
		}
		out = append(out, e)
	}
	return out
}

func (a *App) Commit(context.Context, *abcitypes.RequestCommit) (*abcitypes.ResponseCommit, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state == nil {
		return nil, fmt.Errorf("application is not initialised")
	}
	if err := a.state.Save(a.statePath); err != nil {
		return nil, fmt.Errorf("persist state: %w", err)
	}
	return &abcitypes.ResponseCommit{RetainHeight: 0}, nil
}

// withChainIdentity stamps every query answer with the chain it came from. An
// operator points --rpc at a host and reads an address, a balance or a validator
// list; without the identity in the payload the answer looks the same on testnet
// and on mainnet. A payload that carries a different identity is an error rather
// than an override, because that payload disagrees with the state it was read
// from.
func withChainIdentity(st *ledger.State, v any) (any, error) {
	body := map[string]any{}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Map && rv.Type().Key().Kind() == reflect.String {
		for _, k := range rv.MapKeys() {
			body[k.String()] = rv.MapIndex(k).Interface()
		}
	} else {
		body["result"] = v
	}
	for key, want := range map[string]string{"chain_id": st.ChainID, "network_id": st.NetworkID} {
		if have, ok := body[key]; ok {
			if got, isString := have.(string); !isString || got != want {
				return nil, fmt.Errorf("query payload %s %v disagrees with the state %s", key, have, want)
			}
		}
		body[key] = want
	}
	return body, nil
}

func (a *App) Query(_ context.Context, req *abcitypes.RequestQuery) (*abcitypes.ResponseQuery, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state == nil {
		return &abcitypes.ResponseQuery{Code: 1, Log: "application is not initialised", Height: 0}, nil
	}
	st := a.state
	respond := func(v any) (*abcitypes.ResponseQuery, error) {
		body, err := withChainIdentity(st, v)
		if err != nil {
			return &abcitypes.ResponseQuery{Code: 1, Log: err.Error(), Height: st.Height}, nil
		}
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		return &abcitypes.ResponseQuery{Code: 0, Value: b, Height: st.Height}, nil
	}
	switch req.Path {
	case "/balance":
		addr := string(req.Data)
		return respond(map[string]any{"address": addr, "liquid": st.Liquid(addr), "denom": st.Denom})
	case "/account":
		addr := string(req.Data)
		return respond(map[string]any{"address": addr, "liquid": st.Liquid(addr), "nonce": st.Nonce(addr), "denom": st.Denom})
	case "/allocation":
		id := string(req.Data)
		alloc, ok := st.Allocations[id]
		if !ok {
			return &abcitypes.ResponseQuery{Code: 1, Log: fmt.Sprintf("unknown allocation %q", id), Height: st.Height}, nil
		}
		return respond(map[string]any{
			"allocation": alloc,
			"claimable":  ledger.Claimable(alloc, st.LastBlockTime),
			"height":     st.Height,
			"block_time": st.LastBlockTime,
		})
	case "/supply":
		return respond(st.SupplyView())
	case "/network":
		return respond(map[string]any{
			"profile":         st.Profile,
			"chain_id":        st.ChainID,
			"network_id":      st.NetworkID,
			"height":          st.Height,
			"last_block_time": st.LastBlockTime,
			"tx_count":        st.TxCount,
			"app_hash":        st.HashHex(),
		})
	case "/txcount":
		return respond(map[string]any{"tx_count": st.TxCount})
	case "/staking":
		return respond(st.StakingView())
	case "/staking/params":
		if st.Staking == nil {
			return respond(map[string]any{"enabled": false})
		}
		return respond(st.Staking.Params)
	case "/staking/validator":
		if st.Staking == nil {
			return &abcitypes.ResponseQuery{Code: 1, Log: "staking is not enabled", Height: st.Height}, nil
		}
		id := strings.ToUpper(string(req.Data))
		v, ok := st.Staking.ValidatorView(id)
		if !ok {
			return &abcitypes.ResponseQuery{Code: 1, Log: fmt.Sprintf("unknown validator %q", id), Height: st.Height}, nil
		}
		return respond(v)
	case "/staking/delegations":
		if st.Staking == nil {
			return respond([]any{})
		}
		delegator := string(req.Data)
		out := make([]map[string]any, 0)
		for _, d := range st.Staking.Delegations {
			if delegator == "" || d.Delegator == delegator {
				out = append(out, map[string]any{"delegator": d.Delegator, "validator": d.Validator, "amount": d.Amount})
			}
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i]["validator"] == out[j]["validator"] {
				return out[i]["delegator"].(string) < out[j]["delegator"].(string)
			}
			return out[i]["validator"].(string) < out[j]["validator"].(string)
		})
		return respond(out)
	case "/staking/unbonding":
		if st.Staking == nil {
			return respond([]any{})
		}
		return respond(st.Staking.Unbonding)
	default:
		return &abcitypes.ResponseQuery{Code: 1, Log: fmt.Sprintf("unknown query path %q", req.Path), Height: st.Height}, nil
	}
}

func toExecResult(res *ledger.Result) *abcitypes.ExecTxResult {
	out := &abcitypes.ExecTxResult{Code: res.Code, Codespace: Codespace, Log: res.Log}
	for _, ev := range res.Events {
		e := abcitypes.Event{Type: ev.Type}
		for _, kv := range ev.Attributes {
			e.Attributes = append(e.Attributes, abcitypes.EventAttribute{Key: kv[0], Value: kv[1], Index: true})
		}
		out.Events = append(out.Events, e)
	}
	return out
}

func decodeBase64(s string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(s)
}
