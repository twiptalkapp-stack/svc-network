// Package signer provides a production-shaped consensus signer boundary.
//
// The Signer interface is deliberately small so an HSM, KMS or remote signer
// adapter can implement it without importing CometBFT types. The Guard wraps a
// Signer with a persisted, monotonic (height, round, step) watermark and
// two-phase reservation. It is the component that prevents double-signing when
// a host crashes between signing and returning a signature.
//
// No hardware security is implemented or claimed here. The file signer is a
// devnet convenience; a production deployment must supply a Signer backed by an
// HSM or an independently operated remote signer.
package signer

import (
	"crypto/ed25519"
	"errors"
)

var (
	ErrChainMismatch = errors.New("signer: chain ID mismatch")
	ErrRegression    = errors.New("signer: signing request regressed below the persisted watermark")
	ErrEquivocation  = errors.New("signer: different payload at the same height/round/step")
	ErrState         = errors.New("signer: signing state is invalid or cannot be persisted")
)

// Step is the consensus step encoded in the watermark. Values are ordered so a
// proposal precedes a prevote, which precedes a precommit, at one height and
// round.
type Step int8

const (
	StepNone      Step = 0
	StepProposal  Step = 1
	StepPrevote   Step = 2
	StepPrecommit Step = 3
)

func (s Step) String() string {
	switch s {
	case StepProposal:
		return "proposal"
	case StepPrevote:
		return "prevote"
	case StepPrecommit:
		return "precommit"
	default:
		return "none"
	}
}

// Request is one consensus signing request. SignBytes must be the exact
// canonical bytes the consensus engine will verify.
type Request struct {
	ChainID   string
	Height    int64
	Round     int32
	Step      Step
	SignBytes []byte
}

// Signer is the key boundary. Implementations must be deterministic for the
// same message (ed25519 is), so a retried request after a crash returns the
// same signature.
type Signer interface {
	PublicKey() (ed25519.PublicKey, error)
	Sign(msg []byte) ([]byte, error)
	// Mode is a short, non-secret label such as "file-dev-only" or "hsm".
	Mode() string
}

// Watermark is the highest (height, round, step) an external signer reports.
// It must advance atomically with the signature and must not regress when the
// local watermark file is restored from an older snapshot.
type Watermark struct {
	Height int64 `json:"height"`
	Round  int32 `json:"round"`
	Step   Step  `json:"step"`
}

// RequestSigner is implemented by HSM, KMS, TPM and remote signer adapters.
// The guard uses SignRequest instead of Sign so the external device can bind
// the signature to the consensus position and keep an independent watermark.
type RequestSigner interface {
	SignRequest(Request) ([]byte, error)
	Watermark() (Watermark, error)
}
