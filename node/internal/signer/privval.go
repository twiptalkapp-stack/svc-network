package signer

import (
	"fmt"

	cmted25519 "github.com/cometbft/cometbft/crypto/ed25519"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cometbft/cometbft/types"

	cmtcrypto "github.com/cometbft/cometbft/crypto"
)

// PrivValidator adapts a Guard to CometBFT's types.PrivValidator. The guard,
// not CometBFT's FilePV, owns the monotonic watermark in this mode.
type PrivValidator struct {
	guard   *Guard
	chainID string
}

func NewPrivValidator(g *Guard, chainID string) (*PrivValidator, error) {
	if g == nil {
		return nil, fmt.Errorf("signer: guard is nil")
	}
	if chainID == "" || chainID != g.ChainID() {
		return nil, fmt.Errorf("%w: priv validator chain %q does not match guard chain %q", ErrChainMismatch, chainID, g.ChainID())
	}
	return &PrivValidator{guard: g, chainID: chainID}, nil
}

func (p *PrivValidator) GetPubKey() (cmtcrypto.PubKey, error) {
	return cmted25519.PubKey(p.guard.PublicKey()), nil
}

func (p *PrivValidator) SignVote(chainID string, vote *cmtproto.Vote) error {
	if vote == nil {
		return fmt.Errorf("signer: vote is nil")
	}
	step := StepPrevote
	switch vote.Type {
	case cmtproto.PrevoteType:
		step = StepPrevote
	case cmtproto.PrecommitType:
		step = StepPrecommit
	default:
		return fmt.Errorf("signer: unsupported vote type %d", vote.Type)
	}
	sig, err := p.guard.SignConsensus(Request{
		ChainID:   chainID,
		Height:    vote.Height,
		Round:     vote.Round,
		Step:      step,
		SignBytes: types.VoteSignBytes(chainID, vote),
	})
	if err != nil {
		return err
	}
	vote.Signature = sig
	return nil
}

func (p *PrivValidator) SignProposal(chainID string, proposal *cmtproto.Proposal) error {
	if proposal == nil {
		return fmt.Errorf("signer: proposal is nil")
	}
	sig, err := p.guard.SignConsensus(Request{
		ChainID:   chainID,
		Height:    proposal.Height,
		Round:     proposal.Round,
		Step:      StepProposal,
		SignBytes: types.ProposalSignBytes(chainID, proposal),
	})
	if err != nil {
		return err
	}
	proposal.Signature = sig
	return nil
}
