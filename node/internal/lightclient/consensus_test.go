package lightclient

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/cometbft/cometbft/crypto/tmhash"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	cmtversion "github.com/cometbft/cometbft/proto/tendermint/version"
	"github.com/cometbft/cometbft/types"
	"github.com/cometbft/cometbft/version"

	"github.com/twiptalkapp-stack/svc-network/node/internal/checkpoint"
)

type heightProvider struct {
	chainID string
	blocks  map[int64]*types.LightBlock
}

func (p heightProvider) ChainID() string { return p.chainID }

func (p heightProvider) LightBlock(_ context.Context, height int64) (*types.LightBlock, error) {
	lb, ok := p.blocks[height]
	if !ok {
		return nil, fmt.Errorf("no light block at height %d", height)
	}
	return lb, nil
}

func (p heightProvider) ReportEvidence(context.Context, types.Evidence) error { return nil }

type signedChain struct {
	chainID string
	blocks  map[int64]*types.LightBlock
	base    time.Time
}

// buildSignedChain creates real ed25519-signed CometBFT headers. It uses one
// validator with all voting power so the commit is always a valid 2/3+ quorum.
func buildSignedChain(t *testing.T, heights ...int64) signedChain {
	t.Helper()
	const chainID = "svc-local-consensus-test-1"
	pv := types.NewMockPV()
	pub, err := pv.GetPubKey()
	if err != nil {
		t.Fatal(err)
	}
	vals := types.NewValidatorSet([]*types.Validator{pv.ExtractIntoValidator(10)})
	base := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	blocks := make(map[int64]*types.LightBlock, len(heights))
	lastCommit := &types.Commit{}
	var lastBlockID types.BlockID
	for i, height := range heights {
		ts := base.Add(time.Duration(i) * time.Minute)
		block := types.MakeBlock(height, nil, lastCommit, nil)
		block.Header.Populate(
			cmtversion.Consensus{Block: version.BlockProtocol, App: 0},
			chainID, ts, lastBlockID, vals.Hash(), vals.Hash(),
			types.DefaultConsensusParams().Hash(), tmhash.Sum([]byte("app-hash")), nil, pub.Address(),
		)
		blockID := types.BlockID{
			Hash:          block.Hash(),
			PartSetHeader: types.PartSetHeader{Total: 1, Hash: tmhash.Sum([]byte("parts"))},
		}
		vote, err := types.MakeVote(pv, chainID, 0, height, 0, cmtproto.PrecommitType, blockID, ts)
		if err != nil {
			t.Fatal(err)
		}
		commit := &types.Commit{
			Height:     height,
			Round:      0,
			BlockID:    blockID,
			Signatures: []types.CommitSig{vote.CommitSig()},
		}
		lb := &types.LightBlock{
			SignedHeader: &types.SignedHeader{Header: &block.Header, Commit: commit},
			ValidatorSet: vals,
		}
		if err := lb.ValidateBasic(chainID); err != nil {
			t.Fatalf("height %d fixture is invalid: %v", height, err)
		}
		blocks[height] = lb
		lastCommit = commit
		lastBlockID = blockID
	}
	return signedChain{chainID: chainID, blocks: blocks, base: base}
}

func (c signedChain) provider() heightProvider {
	return heightProvider{chainID: c.chainID, blocks: c.blocks}
}

func (c signedChain) policy() Policy {
	return Policy{
		ChainID:          c.chainID,
		TrustingPeriod:   24 * time.Hour,
		TrustNumerator:   1,
		TrustDenominator: 3,
		CheckpointSHA256: strings.Repeat("cd", 32),
		MaxClockDrift:    time.Minute,
		MaxHeaders:       10,
	}
}

func (c signedChain) checkpoint(t *testing.T, height int64) checkpoint.Checkpoint {
	t.Helper()
	lb := c.blocks[height]
	cp := checkpoint.Checkpoint{
		SchemaVersion:    checkpoint.SchemaVersion,
		ChainID:          c.chainID,
		Height:           uint64(height),
		BlockHash:        hex.EncodeToString(lb.SignedHeader.Hash()),
		AppHash:          hex.EncodeToString(lb.SignedHeader.AppHash),
		ValidatorSetHash: hex.EncodeToString(lb.ValidatorSet.Hash()),
		Timestamp:        lb.SignedHeader.Time.Format(time.RFC3339Nano),
		GenesisSHA256:    strings.Repeat("ab", 32),
		SourceRPC:        "http://127.0.0.1:26657",
		CreatedAt:        "2026-12-17T00:00:00Z",
	}
	if err := cp.Validate(); err != nil {
		t.Fatalf("checkpoint fixture is invalid: %v", err)
	}
	return cp
}

func cloneLightBlock(t *testing.T, lb *types.LightBlock) *types.LightBlock {
	t.Helper()
	pb, err := lb.ToProto()
	if err != nil {
		t.Fatal(err)
	}
	out, err := types.LightBlockFromProto(pb)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestVerifyAcceptsSignedCometBFTCommit(t *testing.T) {
	chain := buildSignedChain(t, 1, 2)
	now := chain.base.Add(10 * time.Minute)
	res, err := Verify(context.Background(), chain.provider(), chain.checkpoint(t, 1), chain.policy(), Options{TargetHeight: 2}, now)
	if err != nil {
		t.Fatalf("valid signed commit was rejected: %v", err)
	}
	if res.Mode != ModeAdjacent || res.HeadersVerified != 1 {
		t.Fatalf("unexpected result: %+v", res)
	}
	if res.TargetHeight != 2 || res.TargetBlockHash == "" || res.TargetValidatorSetHash == "" {
		t.Fatalf("result does not identify the verified target: %+v", res)
	}
}

func TestVerifyRejectsInvalidCommitData(t *testing.T) {
	chain := buildSignedChain(t, 1, 2)
	now := chain.base.Add(10 * time.Minute)

	tests := []struct {
		name   string
		mutate func(*types.LightBlock)
	}{
		{"tampered signature", func(lb *types.LightBlock) {
			lb.Commit.Signatures[0].Signature[0] ^= 0xff
		}},
		{"missing signature", func(lb *types.LightBlock) {
			lb.Commit.Signatures[0] = types.NewCommitSigAbsent()
		}},
		{"commit for another block", func(lb *types.LightBlock) {
			lb.Commit.BlockID.Hash = tmhash.Sum([]byte("another block"))
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			blocks := map[int64]*types.LightBlock{
				1: cloneLightBlock(t, chain.blocks[1]),
				2: cloneLightBlock(t, chain.blocks[2]),
			}
			target := blocks[2]
			tc.mutate(target)
			p := heightProvider{chainID: chain.chainID, blocks: blocks}
			if _, err := Verify(context.Background(), p, chain.checkpoint(t, 1), chain.policy(), Options{TargetHeight: 2}, now); err == nil {
				t.Fatal("invalid commit was accepted")
			}
		})
	}
}

func TestVerifyRejectsMalformedHeader(t *testing.T) {
	chain := buildSignedChain(t, 1, 2)
	now := chain.base.Add(10 * time.Minute)

	tests := []struct {
		name   string
		mutate func(*types.LightBlock)
	}{
		{"missing commit", func(lb *types.LightBlock) { lb.Commit = nil }},
		{"missing header", func(lb *types.LightBlock) { lb.Header = nil }},
		{"wrong chain id", func(lb *types.LightBlock) { lb.Header.ChainID = "svc-local-other-1" }},
		{"wrong height", func(lb *types.LightBlock) { lb.Commit.Height = 3 }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			blocks := map[int64]*types.LightBlock{
				1: cloneLightBlock(t, chain.blocks[1]),
				2: cloneLightBlock(t, chain.blocks[2]),
			}
			tc.mutate(blocks[2])
			p := heightProvider{chainID: chain.chainID, blocks: blocks}
			if _, err := Verify(context.Background(), p, chain.checkpoint(t, 1), chain.policy(), Options{TargetHeight: 2}, now); err == nil {
				t.Fatal("malformed header was accepted")
			}
		})
	}
}

func TestVerifyRejectsIncompleteTargetLightBlock(t *testing.T) {
	chain := buildSignedChain(t, 1, 2)
	now := chain.base.Add(10 * time.Minute)
	for name, target := range map[string]*types.LightBlock{
		"nil block":          nil,
		"empty block":        {},
		"missing header":     {SignedHeader: &types.SignedHeader{}},
		"missing commit":     {SignedHeader: &types.SignedHeader{Header: chain.blocks[2].Header}},
		"missing validators": {SignedHeader: chain.blocks[2].SignedHeader},
	} {
		t.Run(name, func(t *testing.T) {
			blocks := map[int64]*types.LightBlock{1: chain.blocks[1], 2: target}
			p := heightProvider{chainID: chain.chainID, blocks: blocks}
			if _, err := Verify(context.Background(), p, chain.checkpoint(t, 1), chain.policy(), Options{TargetHeight: 2}, now); err == nil {
				t.Fatal("incomplete target light block was accepted")
			}
		})
	}
}

func TestVerifyFullChainRejectsIncompleteIntermediateBlock(t *testing.T) {
	chain := buildSignedChain(t, 1, 2, 3)
	now := chain.base.Add(10 * time.Minute)
	blocks := map[int64]*types.LightBlock{1: chain.blocks[1], 2: nil, 3: chain.blocks[3]}
	p := heightProvider{chainID: chain.chainID, blocks: blocks}
	if _, err := Verify(context.Background(), p, chain.checkpoint(t, 1), chain.policy(), Options{TargetHeight: 3, FullChain: true}, now); err == nil {
		t.Fatal("incomplete intermediate light block was accepted")
	}
}

func TestVerifyRejectsInvalidChainLinkage(t *testing.T) {
	chain := buildSignedChain(t, 1, 2)
	now := chain.base.Add(10 * time.Minute)

	t.Run("validator set discontinuity", func(t *testing.T) {
		chain.blocks[1].Header.NextValidatorsHash = tmhash.Sum([]byte("other validator set"))
		if _, err := Verify(context.Background(), chain.provider(), chain.checkpoint(t, 1), chain.policy(), Options{TargetHeight: 2}, now); err == nil {
			t.Fatal("validator set discontinuity was accepted")
		}
	})

	t.Run("checkpoint anchor mismatch", func(t *testing.T) {
		cp := chain.checkpoint(t, 1)
		cp.BlockHash = strings.Repeat("00", 32)
		if _, err := Verify(context.Background(), chain.provider(), cp, chain.policy(), Options{TargetHeight: 2}, now); err == nil {
			t.Fatal("checkpoint block hash mismatch was accepted")
		}
	})
}
