package signer

import (
	"bytes"
	"crypto/ed25519"
	"errors"
	"path/filepath"
	"testing"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cometbft/cometbft/types"
)

func newTestPrivValidator(t *testing.T) (*PrivValidator, *testSigner) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "signer-state.json")
	s := newTestSigner(21)
	g, err := NewGuard(s, path, "svc-local-privval-test-1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := g.Close(); err != nil {
			t.Errorf("close guard: %v", err)
		}
	})
	pv, err := NewPrivValidator(g, g.ChainID())
	if err != nil {
		t.Fatal(err)
	}
	return pv, s
}

func TestPrivValidatorSignsVoteAndProposal(t *testing.T) {
	pv, s := newTestPrivValidator(t)
	chainID := "svc-local-privval-test-1"
	pub := s.priv.Public().(ed25519.PublicKey)

	proposal := &cmtproto.Proposal{Type: cmtproto.ProposalType, Height: 3, Round: 0}
	if err := pv.SignProposal(chainID, proposal); err != nil {
		t.Fatal(err)
	}
	if !ed25519.Verify(pub, types.ProposalSignBytes(chainID, proposal), proposal.Signature) {
		t.Fatal("proposal signature does not verify")
	}

	vote := &cmtproto.Vote{Type: cmtproto.PrevoteType, Height: 3, Round: 0}
	if err := pv.SignVote(chainID, vote); err != nil {
		t.Fatal(err)
	}
	if !ed25519.Verify(pub, types.VoteSignBytes(chainID, vote), vote.Signature) {
		t.Fatal("prevote signature does not verify")
	}

	precommit := &cmtproto.Vote{Type: cmtproto.PrecommitType, Height: 3, Round: 0}
	if err := pv.SignVote(chainID, precommit); err != nil {
		t.Fatal(err)
	}
	if !ed25519.Verify(pub, types.VoteSignBytes(chainID, precommit), precommit.Signature) {
		t.Fatal("precommit signature does not verify")
	}
}

func TestPrivValidatorRefusesDoubleSignAtSameHeight(t *testing.T) {
	pv, _ := newTestPrivValidator(t)
	chainID := "svc-local-privval-test-1"
	voteA := &cmtproto.Vote{Type: cmtproto.PrevoteType, Height: 4, Round: 0, BlockID: cmtproto.BlockID{Hash: bytes.Repeat([]byte{1}, 32)}}
	if err := pv.SignVote(chainID, voteA); err != nil {
		t.Fatal(err)
	}
	voteB := &cmtproto.Vote{Type: cmtproto.PrevoteType, Height: 4, Round: 0, BlockID: cmtproto.BlockID{Hash: bytes.Repeat([]byte{2}, 32)}}
	if err := pv.SignVote(chainID, voteB); !errors.Is(err, ErrEquivocation) {
		t.Fatalf("expected equivocation error, got %v", err)
	}
	if len(voteB.Signature) != 0 {
		t.Fatal("refused vote was mutated")
	}
}

func TestPrivValidatorRejectsUnsupportedVoteType(t *testing.T) {
	pv, _ := newTestPrivValidator(t)
	vote := &cmtproto.Vote{Type: cmtproto.UnknownType, Height: 1}
	if err := pv.SignVote("svc-local-privval-test-1", vote); err == nil {
		t.Fatal("unsupported vote type was signed")
	}
}

func TestPrivValidatorRejectsChainMismatch(t *testing.T) {
	pv, _ := newTestPrivValidator(t)
	if _, err := NewPrivValidator(nil, "x"); err == nil {
		t.Fatal("nil guard was accepted")
	}
	vote := &cmtproto.Vote{Type: cmtproto.PrevoteType, Height: 1, Round: 0}
	if err := pv.SignVote("svc-local-other-chain", vote); !errors.Is(err, ErrChainMismatch) {
		t.Fatalf("expected chain mismatch, got %v", err)
	}
}
