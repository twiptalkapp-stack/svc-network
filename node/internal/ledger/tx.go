package ledger

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// MaxTxBytes bounds a single encoded transaction. It is applied by the ABCI
// app before decoding, so it is deterministic across nodes.
const MaxTxBytes = 64 * 1024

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

	TxCreateValidator = "stake_create_validator"
	TxDelegate        = "stake_delegate"
	TxUndelegate      = "stake_undelegate"
	TxUnjail          = "stake_unjail"
	TxFundRewards     = "stake_fund_rewards"

	TxGovSubmitProposal = "gov_submit_proposal"
	TxGovVote           = "gov_vote"

	maxMemoLen      = 256
	SignatureDomain = "SVC-TX/1"
	// Staking transactions use a versioned signing domain so that the original
	// transfer/claim signatures remain valid after the new fields were added.
	SignatureDomainStaking = "SVC-TX/2"
	// Governance transactions use a separate domain. They are rejected by this
	// build until D10/D12 are approved, but the signing shape is fixed now.
	SignatureDomainGovernance = "SVC-TX/3"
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

	ValidatorPubKey    string `json:"validator_pubkey,omitempty"`
	ConsensusSignature string `json:"consensus_signature,omitempty"`
	Validator          string `json:"validator,omitempty"`
	Moniker            string `json:"moniker,omitempty"`
	CommissionBps      uint32 `json:"commission_bps,omitempty"`

	ProposalID  uint64 `json:"proposal_id,omitempty"`
	Title       string `json:"title,omitempty"`
	Summary     string `json:"summary,omitempty"`
	PayloadKind string `json:"payload_kind,omitempty"`
	PayloadHash string `json:"payload_hash,omitempty"`
	Option      string `json:"option,omitempty"`
}

func IsStakingTx(t string) bool {
	switch t {
	case TxCreateValidator, TxDelegate, TxUndelegate, TxUnjail, TxFundRewards:
		return true
	}
	return false
}

func IsGovernanceTx(t string) bool {
	return t == TxGovSubmitProposal || t == TxGovVote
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
type signingField struct {
	key   string
	value string
}

func encodeSigningFields(domain string, fields []signingField) ([]byte, error) {
	var b strings.Builder
	b.WriteString(domain)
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

// SigningBytes is the canonical byte string signed by an SVC devnet key.
// Values may not contain newlines; the encoder rejects them, so the layout is
// unambiguous without length prefixes.
func SigningBytes(tx *Tx) ([]byte, error) {
	fields := []signingField{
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
	domain := SignatureDomain
	if IsStakingTx(tx.Type) {
		domain = SignatureDomainStaking
		fields = append(fields,
			signingField{"validator_pubkey", tx.ValidatorPubKey},
			signingField{"consensus_signature", tx.ConsensusSignature},
			signingField{"validator", tx.Validator},
			signingField{"moniker", tx.Moniker},
			signingField{"commission_bps", fmt.Sprintf("%d", tx.CommissionBps)},
		)
	}
	if IsGovernanceTx(tx.Type) {
		domain = SignatureDomainGovernance
		fields = append(fields,
			signingField{"proposal_id", fmt.Sprintf("%d", tx.ProposalID)},
			signingField{"title", tx.Title},
			signingField{"summary", tx.Summary},
			signingField{"payload_kind", tx.PayloadKind},
			signingField{"payload_hash", tx.PayloadHash},
			signingField{"option", tx.Option},
		)
	}
	return encodeSigningFields(domain, fields)
}

// ConsensusRegistrationBytes binds a validator registration to the consensus
// key that will sign blocks. The operator signs the transaction, and the
// consensus key signs this message, so a third party cannot register someone
// else's consensus key and redirect its rewards.
func ConsensusRegistrationBytes(tx *Tx) ([]byte, error) {
	return encodeSigningFields("SVC-CONSENSUS-REG/1", []signingField{
		{"chain_id", tx.ChainID},
		{"operator", tx.Sender},
		{"validator_pubkey", tx.ValidatorPubKey},
		{"moniker", strings.TrimSpace(tx.Moniker)},
		{"commission_bps", fmt.Sprintf("%d", tx.CommissionBps)},
		{"amount", tx.Amount},
		{"nonce", fmt.Sprintf("%d", tx.Nonce)},
	})
}

func SignConsensusRegistration(tx *Tx, priv ed25519.PrivateKey) error {
	pub, ok := priv.Public().(ed25519.PublicKey)
	if !ok {
		return fmt.Errorf("consensus key is not ed25519")
	}
	raw, err := base64.StdEncoding.DecodeString(tx.ValidatorPubKey)
	if err != nil || !bytes.Equal(raw, pub) {
		return fmt.Errorf("consensus key does not match validator_pubkey")
	}
	msg, err := ConsensusRegistrationBytes(tx)
	if err != nil {
		return err
	}
	tx.ConsensusSignature = base64.StdEncoding.EncodeToString(ed25519.Sign(priv, msg))
	return nil
}

func verifyConsensusRegistration(tx *Tx) error {
	raw, err := base64.StdEncoding.DecodeString(tx.ValidatorPubKey)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return fmt.Errorf("validator_pubkey is not a base64 ed25519 public key")
	}
	sig, err := base64.StdEncoding.DecodeString(tx.ConsensusSignature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return fmt.Errorf("consensus_signature is not a base64 ed25519 signature")
	}
	msg, err := ConsensusRegistrationBytes(tx)
	if err != nil {
		return err
	}
	if !ed25519.Verify(ed25519.PublicKey(raw), msg, sig) {
		return fmt.Errorf("consensus signature verification failed")
	}
	return nil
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
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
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

func ValidConsensusAddress(s string) bool {
	if len(s) != 40 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9') && !(c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

func (s *State) validate(tx *SignedTx, blockTime int64, checkNonce bool) *Result {
	switch tx.Type {
	case TxTransfer, TxClaim, TxCreateValidator, TxDelegate, TxUndelegate, TxUnjail, TxFundRewards,
		TxGovSubmitProposal, TxGovVote:
	default:
		return fail(CodeUnknownType, "unsupported transaction type %q", tx.Type)
	}
	if IsGovernanceTx(tx.Type) && !s.GovernanceEnabled() {
		return fail(CodeNotAllowed, "governance is disabled in this build; D10/D12 parameters and an approved authorization are required")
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
	fee := "0"
	if s.FeePolicy != nil {
		if _, err := parseAmount(tx.Fee); err != nil {
			return fail(CodeInvalidFormat, "fee: %v", err)
		}
		if cmpAmount(tx.Fee, s.FeePolicy.MinFee) < 0 {
			return fail(CodeFee, "fee %s is below the network minimum %s", tx.Fee, s.FeePolicy.MinFee)
		}
		fee = tx.Fee
	} else if tx.Fee != "0" {
		return fail(CodeFee, "this network has a zero fee policy; fee must be \"0\"")
	}
	if IsStakingTx(tx.Type) && !s.StakingEnabled() {
		return fail(CodeNotAllowed, "staking is not enabled on this network")
	}
	if _, err := parseAmount(tx.Amount); err != nil {
		return fail(CodeInvalidFormat, "%v", err)
	}
	if tx.Type == TxUnjail || tx.Type == TxGovVote {
		if tx.Amount != "0" {
			return fail(CodeInvalidFormat, "%s must use amount \"0\"", tx.Type)
		}
	} else if isZeroAmount(tx.Amount) {
		return fail(CodeInvalidFormat, "amount must be greater than zero")
	}
	switch tx.Type {
	case TxTransfer, TxClaim:
		if !ValidAddress(tx.To) {
			return fail(CodeInvalidFormat, "recipient is not a valid SVC address")
		}
		// The escrow account is a module account whose balance must equal the
		// open deposits. A user credit would make every later block fail the
		// committed invariant, so ordinary transfers cannot target it.
		if tx.To == GovernanceEscrowAddress() {
			return fail(CodeNotAllowed, "transfers to the governance escrow address are not allowed")
		}
	case TxGovSubmitProposal, TxGovVote:
		if res := s.validateGovernance(tx); res.Code != CodeOK {
			return res
		}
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
	case TxGovSubmitProposal, TxGovVote:
		// validateGovernance already checked the deposit and voting rules.
	case TxClaim:
		alloc := s.vestingAllocationByAddress(tx.Sender)
		if alloc == nil {
			return fail(CodeNotAllowed, "sender has no vesting allocation; claim is not allowed")
		}
		claimable := Claimable(alloc, blockTime)
		if cmpAmount(claimable, tx.Amount) < 0 {
			return fail(CodeNotAllowed, "claim of %s exceeds claimable amount %s", tx.Amount, claimable)
		}
	default:
		if res := s.validateStaking(tx, blockTime); res.Code != CodeOK {
			return res
		}
	}
	required := fee
	switch tx.Type {
	case TxTransfer, TxCreateValidator, TxDelegate, TxFundRewards, TxGovSubmitProposal:
		required = addAmount(tx.Amount, fee)
	case TxClaim:
		// A vesting account starts with no liquid balance. Withhold the fee
		// from the claim proceeds so the first claim is possible; the full
		// tranche is still marked claimed and the fee is credited to treasury.
		if cmpAmount(tx.Amount, fee) < 0 {
			return fail(CodeFee, "claim amount %s is below the network fee %s", tx.Amount, fee)
		}
		required = "0"
	}
	if cmpAmount(s.Liquid(tx.Sender), required) < 0 {
		return fail(CodeFunds, "insufficient liquid balance for amount plus fee: have %s, need %s", s.Liquid(tx.Sender), required)
	}
	return OK()
}

func (s *State) validateStaking(tx *SignedTx, blockTime int64) *Result {
	st := s.Staking
	p := st.Params
	switch tx.Type {
	case TxCreateValidator:
		cons, err := ConsensusAddressFromB64(tx.ValidatorPubKey)
		if err != nil {
			return fail(CodeInvalidFormat, "%v", err)
		}
		if err := verifyConsensusRegistration(&tx.Tx); err != nil {
			return fail(CodeSignature, "consensus key proof: %v", err)
		}
		if st.Validators[cons] != nil {
			return fail(CodeNotAllowed, "validator %s is already registered", cons)
		}
		if m := strings.TrimSpace(tx.Moniker); m == "" || len(tx.Moniker) > 64 {
			return fail(CodeInvalidFormat, "moniker must be 1-64 characters")
		}
		if tx.CommissionBps < p.MinCommissionBps || tx.CommissionBps > p.MaxCommissionBps {
			return fail(CodeNotAllowed, "commission %d bps is outside the approved bounds [%d,%d]", tx.CommissionBps, p.MinCommissionBps, p.MaxCommissionBps)
		}
		if cmpAmount(tx.Amount, p.MinSelfBond) < 0 {
			return fail(CodeNotAllowed, "self bond %s is below min_self_bond %s", tx.Amount, p.MinSelfBond)
		}
		if cmpAmount(s.Liquid(tx.Sender), tx.Amount) < 0 {
			return fail(CodeFunds, "insufficient liquid balance: have %s, need %s", s.Liquid(tx.Sender), tx.Amount)
		}
	case TxDelegate:
		if !ValidConsensusAddress(tx.Validator) {
			return fail(CodeInvalidFormat, "validator must be a 40-character uppercase consensus address")
		}
		v := st.Validators[tx.Validator]
		if v == nil {
			return fail(CodeNotAllowed, "validator %s is not registered", tx.Validator)
		}
		if v.Status == StatusTombstoned {
			return fail(CodeNotAllowed, "validator %s is tombstoned", tx.Validator)
		}
		if cmpAmount(tx.Amount, p.MinDelegation) < 0 {
			return fail(CodeNotAllowed, "delegation %s is below min_delegation %s", tx.Amount, p.MinDelegation)
		}
		if cmpAmount(s.Liquid(tx.Sender), tx.Amount) < 0 {
			return fail(CodeFunds, "insufficient liquid balance: have %s, need %s", s.Liquid(tx.Sender), tx.Amount)
		}
	case TxUndelegate:
		if !ValidConsensusAddress(tx.Validator) {
			return fail(CodeInvalidFormat, "validator must be a 40-character uppercase consensus address")
		}
		v := st.Validators[tx.Validator]
		if v == nil {
			return fail(CodeNotAllowed, "validator %s is not registered", tx.Validator)
		}
		if tx.Sender == v.Operator {
			if cmpAmount(tx.Amount, v.SelfBond) > 0 {
				return fail(CodeFunds, "undelegation %s exceeds self bond %s", tx.Amount, v.SelfBond)
			}
			remaining, _ := subAmount(v.SelfBond, tx.Amount)
			if !isZeroAmount(remaining) && cmpAmount(remaining, p.MinSelfBond) < 0 {
				return fail(CodeNotAllowed, "self bond would fall below min_self_bond %s", p.MinSelfBond)
			}
			if isZeroAmount(remaining) && !isZeroAmount(v.Delegated) {
				return fail(CodeNotAllowed, "cannot remove the self bond while delegations remain")
			}
		} else {
			d := st.Delegations[delegationKey(tx.Sender, tx.Validator)]
			if d == nil {
				return fail(CodeNotAllowed, "sender has no delegation to validator %s", tx.Validator)
			}
			if cmpAmount(tx.Amount, d.Amount) > 0 {
				return fail(CodeFunds, "undelegation %s exceeds delegation %s", tx.Amount, d.Amount)
			}
			remaining, _ := subAmount(d.Amount, tx.Amount)
			if !isZeroAmount(remaining) && cmpAmount(remaining, p.MinDelegation) < 0 {
				return fail(CodeNotAllowed, "delegation would fall below min_delegation %s", p.MinDelegation)
			}
		}
	case TxUnjail:
		if !ValidConsensusAddress(tx.Validator) {
			return fail(CodeInvalidFormat, "validator must be a 40-character uppercase consensus address")
		}
		v := st.Validators[tx.Validator]
		if v == nil {
			return fail(CodeNotAllowed, "validator %s is not registered", tx.Validator)
		}
		if v.Status != StatusJailed {
			return fail(CodeNotAllowed, "validator %s is not jailed", tx.Validator)
		}
		if tx.Sender != v.Operator {
			return fail(CodeNotAllowed, "only the validator operator can unjail %s", tx.Validator)
		}
		if blockTime < v.JailUntil {
			return fail(CodeNotAllowed, "validator %s is jailed until %d", tx.Validator, v.JailUntil)
		}
		if cmpAmount(v.SelfBond, p.MinSelfBond) < 0 {
			return fail(CodeNotAllowed, "validator %s is below min_self_bond and cannot unjail", tx.Validator)
		}
	case TxFundRewards:
		if cmpAmount(s.Liquid(tx.Sender), tx.Amount) < 0 {
			return fail(CodeFunds, "insufficient liquid balance: have %s, need %s", s.Liquid(tx.Sender), tx.Amount)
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
	feeCharged := "0"
	if s.FeePolicy != nil && !isZeroAmount(tx.Fee) && tx.Type != TxClaim {
		treasury := s.TreasuryAddress()
		if treasury == "" {
			return fail(CodeState, "treasury allocation address is missing"), nil
		}
		next, err := subAmount(from.Liquid, tx.Fee)
		if err != nil {
			return fail(CodeState, "deduct fee: %v", err), nil
		}
		from.Liquid = next
		to := s.ensureAccount(treasury)
		to.Liquid = addAmount(to.Liquid, tx.Fee)
		feeCharged = tx.Fee
	}
	if IsStakingTx(tx.Type) {
		res, err := s.executeStaking(tx, from, blockTime)
		if err != nil {
			s.refundFee(tx.Sender, feeCharged)
			return fail(CodeState, "%v", err), nil
		}
		if res.Code != CodeOK {
			s.refundFee(tx.Sender, feeCharged)
			return res, nil
		}
		from.Nonce++
		s.TxCount++
		return res, nil
	}
	if IsGovernanceTx(tx.Type) {
		res, err := s.executeGovernance(tx, from)
		if err != nil {
			s.refundFee(tx.Sender, feeCharged)
			return fail(CodeState, "%v", err), nil
		}
		if res.Code != CodeOK {
			s.refundFee(tx.Sender, feeCharged)
			return res, nil
		}
		from.Nonce++
		s.TxCount++
		return res, nil
	}
	to := s.ensureAccount(tx.To)
	switch tx.Type {
	case TxTransfer:
		next, err := subAmount(from.Liquid, tx.Amount)
		if err != nil {
			s.refundFee(tx.Sender, feeCharged)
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
		credit := tx.Amount
		if s.FeePolicy != nil && !isZeroAmount(tx.Fee) {
			treasury := s.TreasuryAddress()
			if treasury == "" {
				return fail(CodeState, "treasury allocation address is missing"), nil
			}
			next, err := subAmount(tx.Amount, tx.Fee)
			if err != nil {
				return fail(CodeFee, "claim amount %s is below the network fee %s", tx.Amount, tx.Fee), nil
			}
			credit = next
			feeAccount := s.ensureAccount(treasury)
			feeAccount.Liquid = addAmount(feeAccount.Liquid, tx.Fee)
		}
		alloc.Claimed = addAmount(alloc.Claimed, tx.Amount)
		s.TotalClaimed = addAmount(s.TotalClaimed, tx.Amount)
		to.Liquid = addAmount(to.Liquid, credit)
		from.Nonce++
		s.TxCount++
		return &Result{Code: CodeOK, Events: []Event{{
			Type: "claim",
			Attributes: [][2]string{
				{"allocation", alloc.ID},
				{"sender", tx.Sender},
				{"recipient", tx.To},
				{"amount", tx.Amount},
				{"fee", tx.Fee},
				{"denom", s.Denom},
			},
		}}}, nil
	}
	return fail(CodeUnknownType, "unsupported transaction type"), nil
}

// refundFee reverses the fee transfer when execution fails after validation.
// It rolls back only the fee. Partial state mutations from a failed execution
// are not rolled back; the end-of-block invariant check is the backstop. The
// treasury debit is skipped if it would underflow.
func (s *State) refundFee(sender, fee string) {
	if isZeroAmount(fee) {
		return
	}
	if a := s.Accounts[sender]; a != nil {
		a.Liquid = addAmount(a.Liquid, fee)
	}
	treasury := s.TreasuryAddress()
	if t := s.Accounts[treasury]; t != nil {
		if next, err := subAmount(t.Liquid, fee); err == nil {
			t.Liquid = next
		}
	}
}

func (s *State) executeStaking(tx *SignedTx, from *Account, blockTime int64) (*Result, error) {
	st := s.Staking
	switch tx.Type {
	case TxCreateValidator:
		cons, err := ConsensusAddressFromB64(tx.ValidatorPubKey)
		if err != nil {
			return nil, err
		}
		next, err := subAmount(from.Liquid, tx.Amount)
		if err != nil {
			return nil, err
		}
		from.Liquid = next
		v := &Validator{
			ConsensusPubKey:  tx.ValidatorPubKey,
			ConsensusAddress: cons,
			Operator:         tx.Sender,
			Moniker:          strings.TrimSpace(tx.Moniker),
			CommissionBps:    tx.CommissionBps,
			SelfBond:         tx.Amount,
			Delegated:        "0",
			Status:           StatusBonded,
			WindowStart:      s.Height + 1,
		}
		st.Validators[cons] = v
		st.addBonded(tx.Amount)
		return &Result{Code: CodeOK, Events: []Event{{Type: "validator_created", Attributes: [][2]string{
			{"validator", cons}, {"operator", tx.Sender}, {"self_bond", tx.Amount}, {"commission_bps", fmt.Sprintf("%d", tx.CommissionBps)},
		}}}}, nil
	case TxDelegate:
		next, err := subAmount(from.Liquid, tx.Amount)
		if err != nil {
			return nil, err
		}
		from.Liquid = next
		v := st.Validators[tx.Validator]
		if tx.Sender == v.Operator {
			v.SelfBond = addAmount(v.SelfBond, tx.Amount)
			// A validator that lost its self bond (for example after a slash)
			// can be re-bonded by its operator once the approved minimum is
			// met again.
			if v.Status == StatusInactive && cmpAmount(v.SelfBond, st.Params.MinSelfBond) >= 0 {
				v.Status = StatusBonded
				v.WindowStart = s.Height + 1
				v.JailUntil = 0
				st.PendingUpdate = true
			}
		} else {
			key := delegationKey(tx.Sender, tx.Validator)
			if d := st.Delegations[key]; d != nil {
				d.Amount = addAmount(d.Amount, tx.Amount)
			} else {
				st.Delegations[key] = &Delegation{Delegator: tx.Sender, Validator: tx.Validator, Amount: tx.Amount}
			}
			v.Delegated = addAmount(v.Delegated, tx.Amount)
		}
		st.addBonded(tx.Amount)
		return &Result{Code: CodeOK, Events: []Event{{Type: "delegate", Attributes: [][2]string{
			{"delegator", tx.Sender}, {"validator", tx.Validator}, {"amount", tx.Amount},
		}}}}, nil
	case TxUndelegate:
		v := st.Validators[tx.Validator]
		if tx.Sender == v.Operator {
			v.SelfBond, _ = subAmount(v.SelfBond, tx.Amount)
			if isZeroAmount(v.SelfBond) {
				v.Status = StatusInactive
			}
		} else {
			key := delegationKey(tx.Sender, tx.Validator)
			d := st.Delegations[key]
			d.Amount, _ = subAmount(d.Amount, tx.Amount)
			if isZeroAmount(d.Amount) {
				delete(st.Delegations, key)
			}
			v.Delegated, _ = subAmount(v.Delegated, tx.Amount)
		}
		if err := st.subBonded(tx.Amount); err != nil {
			return nil, err
		}
		entry := &UnbondingEntry{
			ID:             st.NextUnbondingID,
			Delegator:      tx.Sender,
			Validator:      tx.Validator,
			Amount:         tx.Amount,
			CompletionTime: addSeconds(blockTime, st.Params.UnbondingSeconds),
			CreationHeight: unbondingCreationHeight(s.Height),
		}
		st.NextUnbondingID++
		st.Unbonding = append(st.Unbonding, entry)
		st.PendingUpdate = true
		return &Result{Code: CodeOK, Events: []Event{{Type: "undelegate", Attributes: [][2]string{
			{"delegator", tx.Sender}, {"validator", tx.Validator}, {"amount", tx.Amount},
			{"unbonding_id", fmt.Sprintf("%d", entry.ID)}, {"completion_time", fmt.Sprintf("%d", entry.CompletionTime)},
		}}}}, nil
	case TxUnjail:
		v := st.Validators[tx.Validator]
		v.Status = StatusBonded
		v.MissedBlocks = 0
		v.WindowStart = s.Height + 1
		v.JailUntil = 0
		st.PendingUpdate = true
		return &Result{Code: CodeOK, Events: []Event{{Type: "unjail", Attributes: [][2]string{
			{"validator", tx.Validator},
		}}}}, nil
	case TxFundRewards:
		next, err := subAmount(from.Liquid, tx.Amount)
		if err != nil {
			return nil, err
		}
		from.Liquid = next
		st.RewardPool = addAmount(st.RewardPool, tx.Amount)
		return &Result{Code: CodeOK, Events: []Event{{Type: "fund_rewards", Attributes: [][2]string{
			{"sender", tx.Sender}, {"amount", tx.Amount},
		}}}}, nil
	}
	return fail(CodeUnknownType, "unsupported staking transaction type"), nil
}

// unbondingCreationHeight clamps to the first real block height. State created
// outside a block (tests, tooling) has height 0, but no consensus block has a
// height below 1.
func unbondingCreationHeight(height int64) int64 {
	if height < 1 {
		return 1
	}
	return height
}
