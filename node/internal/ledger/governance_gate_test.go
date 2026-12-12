package ledger

import (
	"bytes"
	"strings"
	"testing"
)

func TestGovernanceSigningBindsPayload(t *testing.T) {
	tx := &Tx{
		Type: TxGovVote, ChainID: "svc-local-test-1", Sender: "svc" + strings.Repeat("0", 40),
		Nonce: 1, Amount: "0", Fee: "0", ProposalID: 7, Option: "yes",
	}
	first, err := SigningBytes(tx)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(first, []byte(SignatureDomainGovernance+"\n")) {
		t.Fatalf("governance signing domain missing: %q", first)
	}
	tx.Option = "no"
	second, err := SigningBytes(tx)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(first, second) {
		t.Fatal("changing the vote option did not change the signing bytes")
	}
}

func TestGovernanceGenesisIsDisabledOnly(t *testing.T) {
	g, _ := testGenesis(t)
	g.Governance = &GovernanceGenesis{Enabled: false}
	if err := ValidateGenesis(g); err != nil {
		t.Fatalf("disabled governance genesis was rejected: %v", err)
	}
	g.Governance.Enabled = true
	err := ValidateGenesis(g)
	if err == nil || !strings.Contains(err.Error(), "governance.enabled=true is not supported") {
		t.Fatalf("enabled governance genesis was not rejected: %v", err)
	}
}

func TestGovernanceTransactionsFailClosedWithoutStateChange(t *testing.T) {
	st, privs := mustState(t)
	pub := mustPub(t, privs["treasury"])
	addr := AddressFromPublicKey(pub)
	before, err := st.Hash()
	if err != nil {
		t.Fatal(err)
	}

	for _, typ := range []string{TxGovSubmitProposal, TxGovVote} {
		tx := newTx(st, pub, typ, "", "0", 0)
		tx.Title = "test proposal"
		tx.Summary = "disabled gate test"
		tx.PayloadKind = "text"
		tx.PayloadHash = strings.Repeat("ab", 32)
		tx.Option = "yes"
		signed := sign(t, privs["treasury"], tx)

		if res := st.CheckTx(signed, st.LastBlockTime); res.Code != CodeNotAllowed {
			t.Fatalf("%s CheckTx code = %d, want %d", typ, res.Code, CodeNotAllowed)
		}
		res, err := st.Execute(signed, st.LastBlockTime)
		if err != nil {
			t.Fatalf("%s Execute error: %v", typ, err)
		}
		if res.Code != CodeNotAllowed {
			t.Fatalf("%s Execute code = %d, want %d", typ, res.Code, CodeNotAllowed)
		}
		if got := st.Nonce(addr); got != 0 {
			t.Fatalf("%s changed nonce to %d", typ, got)
		}
	}

	after, err := st.Hash()
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("disabled governance transaction changed the state hash")
	}
}
