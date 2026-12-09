package ledger

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	CodeOK            uint32 = 0
	CodeInvalidFormat uint32 = 1
	CodeSignature     uint32 = 2
	CodeNonce         uint32 = 3
	CodeFunds         uint32 = 4
	CodeUnknownType   uint32 = 5
	CodeChainID       uint32 = 6
	CodeNotAllowed    uint32 = 7
	CodeFee           uint32 = 9
	CodeState         uint32 = 10

	TxTransfer = "transfer"
	TxClaim    = "claim"

	maxMemoLen      = 256
	SignatureDomain = "SVC-TX/1"
)

type Tx struct {
	Type    string `json:"type"`
	ChainID string `json:"chain_id"`
	Sender  string `json:"sender"`
	PubKey  string `json:"pubkey"`
	Nonce   uint64 `json:"nonce"`
	To      string `json:"to,omitempty"`
	Amount  string `json:"amount"`
	Fee     string `json:"fee"`
	Memo    string `json:"memo,omitempty"`
}

type SignedTx struct {
	Tx
	Signature string `json:"signature"`
}

type Event struct {
	Type       string      `json:"type"`
	Attributes [][2]string `json:"attributes"`
}

type Result struct {
	Code   uint32  `json:"code"`
	Log    string  `json:"log"`
	Events []Event `json:"events,omitempty"`
}

func OK() *Result { return &Result{Code: CodeOK} }

func fail(code uint32, format string, args ...any) *Result {
	return &Result{Code: code, Log: fmt.Sprintf(format, args...)}
}

// ValidAddress reports whether s is an SVC devnet address:
// "svc" followed by 20 bytes of SHA-256(pubkey) in lowercase hex.
func ValidAddress(s string) bool {
	if len(s) != 3+40 || !strings.HasPrefix(s, "svc") {
		return false
	}
	for _, c := range s[3:] {
		if !(c >= '0' && c <= '9') && !(c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func AddressFromPublicKey(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return "svc" + hex.EncodeToString(h[:20])
}

// SigningBytes is the canonical byte string signed by an SVC devnet key.
// Values may not contain newlines; the encoder rejects them, so the layout is
// unambiguous without length prefixes.
func SigningBytes(tx *Tx) ([]byte, error) {
	fields := []struct {
		key   string
		value string
	}{
		{"type", tx.Type},
		{"chain_id", tx.ChainID},
		{"sender", tx.Sender},
		{"pubkey", tx.PubKey},
		{"nonce", fmt.Sprintf("%d", tx.Nonce)},
		{"to", tx.To},
		{"amount", tx.Amount},
		{"fee", tx.Fee},
		{"memo", tx.Memo},
	}
	var b strings.Builder
	b.WriteString(SignatureDomain)
	b.WriteString("\n")
	for _, f := range fields {
		if strings.ContainsAny(f.value, "\r\n") {
			return nil, fmt.Errorf("field %s must not contain a newline", f.key)
		}
		b.WriteString(f.key)
		b.WriteString("=")
		b.WriteString(f.value)
		b.WriteString("\n")
	}
	return []byte(b.String()), nil
}

func SignTx(tx *Tx, priv ed25519.PrivateKey) (*SignedTx, error) {
	msg, err := SigningBytes(tx)
	if err != nil {
		return nil, err
	}
	sig := ed25519.Sign(priv, msg)
	return &SignedTx{Tx: *tx, Signature: base64.StdEncoding.EncodeToString(sig)}, nil
}

func DecodeSignedTx(b []byte) (*SignedTx, error) {
	var tx SignedTx
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&tx); err != nil {
		return nil, fmt.Errorf("cannot decode transaction: %w", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("trailing data after transaction")
	}
	return &tx, nil
}

func EncodeSignedTx(tx *SignedTx) ([]byte, error) {
	return json.Marshal(tx)
}

func verifySignature(tx *SignedTx) (ed25519.PublicKey, *Result) {
	pub, err := base64.StdEncoding.DecodeString(tx.PubKey)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return nil, fail(CodeSignature, "pubkey is not a base64 ed25519 public key")
	}
	if AddressFromPublicKey(pub) != tx.Sender {
		return nil, fail(CodeSignature, "sender address does not match the public key")
	}
	sig, err := base64.StdEncoding.DecodeString(tx.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return nil, fail(CodeSignature, "signature is not a base64 ed25519 signature")
	}
	msg, err := SigningBytes(&tx.Tx)
	if err != nil {
		return nil, fail(CodeInvalidFormat, "%v", err)
	}
	if !ed25519.Verify(pub, msg, sig) {
		return nil, fail(CodeSignature, "signature verification failed")
	}
	return pub, nil
}

func (s *State) validate(tx *SignedTx, blockTime int64, checkNonce bool) *Result {
	if tx.Type != TxTransfer && tx.Type != TxClaim {
		return fail(CodeUnknownType, "unsupported transaction type %q", tx.Type)
	}
	if tx.ChainID != s.ChainID {
		return fail(CodeChainID, "chain_id %q does not match network chain_id %q", tx.ChainID, s.ChainID)
	}
	if !ValidAddress(tx.Sender) {
		return fail(CodeInvalidFormat, "sender is not a valid SVC address")
	}
	if len(tx.Memo) > maxMemoLen {
		return fail(CodeInvalidFormat, "memo exceeds %d bytes", maxMemoLen)
	}
	if tx.Fee != "0" {
		return fail(CodeFee, "this devnet has a zero fee policy; fee must be \"0\" (fee schedule requires founder approval)")
	}
	if _, err := parseAmount(tx.Amount); err != nil {
		return fail(CodeInvalidFormat, "%v", err)
	}
	if isZeroAmount(tx.Amount) {
		return fail(CodeInvalidFormat, "amount must be greater than zero")
	}
	if !ValidAddress(tx.To) {
		return fail(CodeInvalidFormat, "recipient is not a valid SVC address")
	}
	if _, res := verifySignature(tx); res != nil {
		return res
	}
	if checkNonce {
		want := s.Nonce(tx.Sender)
		if tx.Nonce != want {
			return fail(CodeNonce, "nonce %d does not match account nonce %d", tx.Nonce, want)
		}
	}

	switch tx.Type {
	case TxTransfer:
		if cmpAmount(s.Liquid(tx.Sender), tx.Amount) < 0 {
			return fail(CodeFunds, "insufficient liquid balance: have %s, need %s", s.Liquid(tx.Sender), tx.Amount)
		}
	case TxClaim:
		alloc := s.vestingAllocationByAddress(tx.Sender)
		if alloc == nil {
			return fail(CodeNotAllowed, "sender has no vesting allocation; claim is not allowed")
		}
		claimable := Claimable(alloc, blockTime)
		if cmpAmount(claimable, tx.Amount) < 0 {
			return fail(CodeNotAllowed, "claim of %s exceeds claimable amount %s", tx.Amount, claimable)
		}
	}
	return OK()
}

func (s *State) vestingAllocationByAddress(address string) *Allocation {
	for _, a := range s.Allocations {
		if a.Kind == KindVesting && a.Address == address {
			return a
		}
	}
	return nil
}

// CheckTx validates against committed state without mutating it.
func (s *State) CheckTx(tx *SignedTx, blockTime int64) *Result {
	return s.validate(tx, blockTime, true)
}

// Execute applies a transaction. It assumes CheckTx semantics and re-validates.
func (s *State) Execute(tx *SignedTx, blockTime int64) (*Result, error) {
	if res := s.validate(tx, blockTime, true); res.Code != CodeOK {
		return res, nil
	}
	from := s.ensureAccount(tx.Sender)
	to := s.ensureAccount(tx.To)
	switch tx.Type {
	case TxTransfer:
		next, err := subAmount(from.Liquid, tx.Amount)
		if err != nil {
			return fail(CodeState, "%v", err), nil
		}
		from.Liquid = next
		to.Liquid = addAmount(to.Liquid, tx.Amount)
		from.Nonce++
		s.TxCount++
		return &Result{Code: CodeOK, Events: []Event{{
			Type: "transfer",
			Attributes: [][2]string{
				{"sender", tx.Sender},
				{"recipient", tx.To},
				{"amount", tx.Amount},
				{"denom", s.Denom},
			},
		}}}, nil
	case TxClaim:
		alloc := s.vestingAllocationByAddress(tx.Sender)
		if alloc == nil {
			return fail(CodeState, "vesting allocation disappeared"), nil
		}
		claimed, err := addAmount(alloc.Claimed, tx.Amount), error(nil)
		if err != nil {
			return fail(CodeState, "%v", err), nil
		}
		alloc.Claimed = claimed
		s.TotalClaimed = addAmount(s.TotalClaimed, tx.Amount)
		to.Liquid = addAmount(to.Liquid, tx.Amount)
		from.Nonce++
		s.TxCount++
		return &Result{Code: CodeOK, Events: []Event{{
			Type: "claim",
			Attributes: [][2]string{
				{"allocation", alloc.ID},
				{"sender", tx.Sender},
				{"recipient", tx.To},
				{"amount", tx.Amount},
				{"denom", s.Denom},
			},
		}}}, nil
	}
	return fail(CodeUnknownType, "unsupported transaction type"), nil
}
