// Package app implements the SVC ABCI application: a deterministic ledger for
// the approved supply schedule, signed transfers, and monthly vesting claims.
// It is driven by a BFT consensus engine and contains no consensus logic.
package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	abcitypes "github.com/cometbft/cometbft/abci/types"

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
	if gs.ChainID != req.ChainId {
		return nil, fmt.Errorf("app_state chain_id %q does not match genesis chain_id %q", gs.ChainID, req.ChainId)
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

func (a *App) CheckTx(_ context.Context, req *abcitypes.RequestCheckTx) (*abcitypes.ResponseCheckTx, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state == nil {
		return &abcitypes.ResponseCheckTx{Code: ledger.CodeState, Codespace: Codespace, Log: "application is not initialised"}, nil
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
	blockTime := req.Time.Unix()
	if blockTime < a.state.LastBlockTime {
		return nil, fmt.Errorf("block time %d is before last block time %d", blockTime, a.state.LastBlockTime)
	}
	a.state.Height = req.Height
	a.state.LastBlockTime = blockTime

	results := make([]*abcitypes.ExecTxResult, len(req.Txs))
	for i, raw := range req.Txs {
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
	h, err := a.state.Hash()
	if err != nil {
		return nil, err
	}
	a.appHash = h
	return &abcitypes.ResponseFinalizeBlock{TxResults: results, AppHash: h}, nil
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

func (a *App) Query(_ context.Context, req *abcitypes.RequestQuery) (*abcitypes.ResponseQuery, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state == nil {
		return &abcitypes.ResponseQuery{Code: 1, Log: "application is not initialised", Height: 0}, nil
	}
	st := a.state
	respond := func(v any) (*abcitypes.ResponseQuery, error) {
		b, err := json.Marshal(v)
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

type byteReader struct {
	b []byte
	i int
}

func newBytesReader(b []byte) *byteReader { return &byteReader{b: b} }

func (r *byteReader) Read(p []byte) (int, error) {
	if r.i >= len(r.b) {
		return 0, fmt.Errorf("EOF")
	}
	n := copy(p, r.b[r.i:])
	r.i += n
	return n, nil
}
