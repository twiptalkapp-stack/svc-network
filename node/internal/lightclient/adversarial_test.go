package lightclient

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	cmttypes "github.com/cometbft/cometbft/types"
)

type stubProvider struct {
	chainID string
	block   *cmttypes.LightBlock
	err     error
}

func (s stubProvider) ChainID() string { return s.chainID }

func (s stubProvider) LightBlock(context.Context, int64) (*cmttypes.LightBlock, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.block, nil
}

func (s stubProvider) ReportEvidence(context.Context, cmttypes.Evidence) error { return nil }

func TestVerifyRejectsCheckpointChainMismatchBeforeFetching(t *testing.T) {
	cp := testCheckpoint(t)
	pol := Policy{
		ChainID:          "svc-local-other-1",
		TrustingPeriod:   time.Hour,
		TrustNumerator:   1,
		TrustDenominator: 3,
		CheckpointSHA256: strings.Repeat("ab", 32),
		MaxHeaders:       10,
		CheckpointMaxAge: 7 * 24 * time.Hour,
	}
	_, err := Verify(context.Background(), stubProvider{chainID: pol.ChainID, err: errors.New("must not fetch")}, cp, pol, Options{}, time.Now())
	if err == nil || !strings.Contains(err.Error(), "does not match policy") {
		t.Fatalf("checkpoint chain mismatch was not rejected before fetch: %v", err)
	}
}

func TestVerifyRejectsProviderChainMismatchBeforeFetching(t *testing.T) {
	cp := testCheckpoint(t)
	pol := Policy{
		ChainID:          cp.ChainID,
		TrustingPeriod:   time.Hour,
		TrustNumerator:   1,
		TrustDenominator: 3,
		CheckpointSHA256: strings.Repeat("ab", 32),
		MaxHeaders:       10,
		CheckpointMaxAge: 7 * 24 * time.Hour,
	}
	_, err := Verify(context.Background(), stubProvider{chainID: "svc-local-other-1", err: errors.New("must not fetch")}, cp, pol, Options{}, time.Now())
	if err == nil || !strings.Contains(err.Error(), "provider chain_id") {
		t.Fatalf("provider chain mismatch was not rejected before fetch: %v", err)
	}
}

func TestFetchTargetRejectsNonIncreasingHeight(t *testing.T) {
	for _, requested := range []int64{0, 42, 41} {
		_, err := fetchTarget(context.Background(), stubProvider{err: errors.New("must not fetch")}, requested, 42)
		if requested == 0 {
			if err == nil {
				t.Fatal("a zero target should have failed because the stub has no block")
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), "must be greater than checkpoint") {
			t.Fatalf("target %d was not rejected: %v", requested, err)
		}
	}
}

func TestVerifyAnchorRejectsIncompleteBlock(t *testing.T) {
	cp := testCheckpoint(t)
	if err := verifyAnchor(cp, nil); err == nil {
		t.Fatal("nil light block was accepted")
	}
	if err := verifyAnchor(cp, &cmttypes.LightBlock{}); err == nil {
		t.Fatal("incomplete light block was accepted")
	}
}
