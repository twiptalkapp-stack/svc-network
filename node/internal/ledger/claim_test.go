package ledger

import (
	"crypto/ed25519"
	"encoding/base64"
	"testing"
)

func TestClaimValidationMatrix(t *testing.T) {
	st, privs := mustState(t)
	founderPub := privs["founder"].Public().(ed25519.PublicKey)
	founder := AddressFromPublicKey(founderPub)
	treasuryPub := privs["treasury"].Public().(ed25519.PublicKey)
	participationPub := privs["participation"].Public().(ed25519.PublicKey)
	oneTranche := VestedAmount(FounderTotal, FounderTranches, 1)
	at := st.LastBlockTime + MonthSeconds

	valid := func() *Tx {
		return newTx(st, founderPub, TxClaim, founder, oneTranche, 0)
	}

	tests := []struct {
		name string
		tx   *Tx
		priv ed25519.PrivateKey
		at   int64
		want uint32
	}{
		{"valid one tranche", valid(), privs["founder"], at, CodeOK},
		{"wrong chain id", func() *Tx {
			tx := valid()
			tx.ChainID = "svc-local-other-1"
			return tx
		}(), privs["founder"], at, CodeChainID},
		{"wrong nonce", func() *Tx {
			tx := valid()
			tx.Nonce = 7
			return tx
		}(), privs["founder"], at, CodeNonce},
		{"before first tranche", valid(), privs["founder"], at - 1, CodeNotAllowed},
		{"over claimable", func() *Tx {
			tx := valid()
			tx.Amount = addAmount(oneTranche, "1")
			return tx
		}(), privs["founder"], at, CodeNotAllowed},
		{"zero amount", func() *Tx {
			tx := valid()
			tx.Amount = "0"
			return tx
		}(), privs["founder"], at, CodeInvalidFormat},
		{"invalid recipient", func() *Tx {
			tx := valid()
			tx.To = "not-an-address"
			return tx
		}(), privs["founder"], at, CodeInvalidFormat},
		{"non-zero fee", func() *Tx {
			tx := valid()
			tx.Fee = "1"
			return tx
		}(), privs["founder"], at, CodeFee},
		{"no vesting allocation", newTx(st, treasuryPub, TxClaim, AddressFromPublicKey(treasuryPub), "1", 0), privs["treasury"], at, CodeNotAllowed},
		{"locked allocation", newTx(st, participationPub, TxClaim, AddressFromPublicKey(participationPub), "1", 0), privs["participation"], at, CodeNotAllowed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			signed := sign(t, tc.priv, tc.tx)
			if res := st.CheckTx(signed, tc.at); res.Code != tc.want {
				t.Fatalf("code %d, want %d: %s", res.Code, tc.want, res.Log)
			}
		})
	}

	// A tampered signature is rejected and does not consume the nonce.
	tampered := sign(t, privs["founder"], valid())
	sig, _ := base64.StdEncoding.DecodeString(tampered.Signature)
	sig[0] ^= 0xff
	tampered.Signature = base64.StdEncoding.EncodeToString(sig)
	if res := st.CheckTx(tampered, at); res.Code != CodeSignature {
		t.Fatalf("tampered signature code %d: %s", res.Code, res.Log)
	}

	// Execute the valid claim, then a replay must fail on the nonce.
	if res, err := st.Execute(sign(t, privs["founder"], valid()), at); err != nil || res.Code != CodeOK {
		t.Fatalf("execute claim: %v %+v", err, res)
	}
	if res := st.CheckTx(sign(t, privs["founder"], valid()), at); res.Code != CodeNonce {
		t.Fatalf("replay code %d: %s", res.Code, res.Log)
	}

	// A failed over-claim must not consume the nonce; the next valid claim
	// with the same nonce succeeds.
	secondAt := at + MonthSeconds
	second := VestedAmount(FounderTotal, FounderTranches, 2)
	second = subAmountForTest(t, second, oneTranche)
	over := newTx(st, founderPub, TxClaim, founder, addAmount(second, "1"), 1)
	if res := st.CheckTx(sign(t, privs["founder"], over), secondAt); res.Code != CodeNotAllowed {
		t.Fatalf("over-claim code %d: %s", res.Code, res.Log)
	}
	ok := newTx(st, founderPub, TxClaim, founder, second, 1)
	if res, err := st.Execute(sign(t, privs["founder"], ok), secondAt); err != nil || res.Code != CodeOK {
		t.Fatalf("second claim: %v %+v", err, res)
	}
}

func TestVestingAndLockedBalancesCannotBeTransferredBeforeClaim(t *testing.T) {
	st, privs := mustState(t)
	founderPub := privs["founder"].Public().(ed25519.PublicKey)
	founder := AddressFromPublicKey(founderPub)
	participationPub := privs["participation"].Public().(ed25519.PublicKey)
	participation := AddressFromPublicKey(participationPub)
	recipient := AddressFromPublicKey(privs["treasury"].Public().(ed25519.PublicKey))

	for _, tc := range []struct {
		name string
		pub  ed25519.PublicKey
		priv ed25519.PrivateKey
	}{
		{"vesting allocation", founderPub, privs["founder"]},
		{"locked allocation", participationPub, privs["participation"]},
	} {
		tx := newTx(st, tc.pub, TxTransfer, recipient, "1", 0)
		if res := st.CheckTx(sign(t, tc.priv, tx), st.LastBlockTime); res.Code != CodeFunds {
			t.Fatalf("%s transfer code %d: %s", tc.name, res.Code, res.Log)
		}
	}

	// After a claim the founder may transfer exactly the claimed amount.
	oneTranche := VestedAmount(FounderTotal, FounderTranches, 1)
	at := st.LastBlockTime + MonthSeconds
	if res, err := st.Execute(sign(t, privs["founder"], newTx(st, founderPub, TxClaim, founder, oneTranche, 0)), at); err != nil || res.Code != CodeOK {
		t.Fatalf("claim: %v %+v", err, res)
	}
	if res, err := st.Execute(sign(t, privs["founder"], newTx(st, founderPub, TxTransfer, recipient, oneTranche, 1)), at); err != nil || res.Code != CodeOK {
		t.Fatalf("transfer claimed amount: %v %+v", err, res)
	}
	if res := st.CheckTx(sign(t, privs["founder"], newTx(st, founderPub, TxTransfer, recipient, "1", 2)), at); res.Code != CodeFunds {
		t.Fatalf("transfer after spending claimed amount code %d: %s", res.Code, res.Log)
	}
	if st.Liquid(participation) != "0" {
		t.Fatalf("locked allocation address gained liquid: %s", st.Liquid(participation))
	}
}

func subAmountForTest(t *testing.T, a, b string) string {
	t.Helper()
	out, err := subAmount(a, b)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
