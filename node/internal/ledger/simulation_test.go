package ledger

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/big"
	"math/rand"
	"sort"
	"testing"
)

// This is a deterministic in-process model of the staking ledger. It does not
// replace real BFT consensus; it drives the ledger through many randomized
// stake, slash, downtime, unbonding and reward paths and asserts the supply and
// state invariants after every simulated block.

type simActor struct {
	priv ed25519.PrivateKey
	addr string
}

func simKey(i int) ed25519.PrivateKey {
	var seed [ed25519.SeedSize]byte
	seed[0] = 0x33
	binary.BigEndian.PutUint64(seed[len(seed)-8:], uint64(i)+1)
	return ed25519.NewKeyFromSeed(seed[:])
}

func simActorAt(i int) simActor {
	priv := simKey(50000 + i)
	return simActor{priv: priv, addr: AddressFromPublicKey(priv.Public().(ed25519.PublicKey))}
}

func simSign(t *testing.T, st *State, priv ed25519.PrivateKey, tx *Tx, consKey ed25519.PrivateKey) *SignedTx {
	t.Helper()
	pub := priv.Public().(ed25519.PublicKey)
	tx.Sender = AddressFromPublicKey(pub)
	tx.PubKey = base64.StdEncoding.EncodeToString(pub)
	tx.ChainID = st.ChainID
	tx.Nonce = st.Nonce(tx.Sender)
	if tx.Fee == "" {
		tx.Fee = "0"
	}
	if consKey != nil {
		if err := SignConsensusRegistration(tx, consKey); err != nil {
			t.Fatalf("sign consensus registration: %v", err)
		}
	}
	signed, err := SignTx(tx, priv)
	if err != nil {
		t.Fatalf("sign tx: %v", err)
	}
	return signed
}

func simApply(t *testing.T, st *State, signed *SignedTx, blockTime int64) *Result {
	t.Helper()
	res, err := st.Execute(signed, blockTime)
	if err != nil {
		t.Fatalf("execute tx: %v", err)
	}
	return res
}

func simExecute(t *testing.T, st *State, priv ed25519.PrivateKey, tx *Tx, blockTime int64, consKey ed25519.PrivateKey) *Result {
	t.Helper()
	return simApply(t, st, simSign(t, st, priv, tx, consKey), blockTime)
}

func simSortedValidatorIDs(st *State) []string {
	ids := make([]string, 0, len(st.Staking.Validators))
	for id := range st.Staking.Validators {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func simRandomAmount(rng *rand.Rand, upper string) string {
	u := mustAmount(upper)
	if u.Sign() <= 0 {
		return "0"
	}
	limit := new(big.Int).Add(u, big.NewInt(1))
	n := new(big.Int).Rand(rng, limit)
	if n.Sign() == 0 {
		n.SetInt64(1)
	}
	return formatAmount(n)
}

func simRandomAction(t *testing.T, st *State, rng *rand.Rand, actors []simActor, treasury ed25519.PrivateKey, height, blockTime int64) {
	t.Helper()
	ids := simSortedValidatorIDs(st)
	if len(ids) == 0 {
		return
	}
	switch rng.Intn(8) {
	case 0: // transfer from a funded actor
		from := actors[rng.Intn(len(actors))]
		liquid := st.Liquid(from.addr)
		if isZeroAmount(liquid) {
			return
		}
		to := actors[rng.Intn(len(actors))].addr
		simExecute(t, st, from.priv, &Tx{Type: TxTransfer, To: to, Amount: simRandomAmount(rng, liquid)}, blockTime, nil)
	case 1: // delegate from an actor to a live validator
		from := actors[rng.Intn(len(actors))]
		liquid := st.Liquid(from.addr)
		if isZeroAmount(liquid) {
			return
		}
		id := ids[rng.Intn(len(ids))]
		if st.Staking.Validators[id].Status == StatusTombstoned {
			return
		}
		amount := simRandomAmount(rng, liquid)
		if cmpAmount(amount, st.Staking.Params.MinDelegation) < 0 {
			return
		}
		simExecute(t, st, from.priv, &Tx{Type: TxDelegate, Validator: id, Amount: amount}, blockTime, nil)
	case 2: // undelegate from an existing delegation
		keys := make([]string, 0, len(st.Staking.Delegations))
		for k := range st.Staking.Delegations {
			keys = append(keys, k)
		}
		if len(keys) == 0 {
			return
		}
		sort.Strings(keys)
		d := st.Staking.Delegations[keys[rng.Intn(len(keys))]]
		var owner simActor
		found := false
		for _, a := range actors {
			if a.addr == d.Delegator {
				owner, found = a, true
				break
			}
		}
		if !found {
			return
		}
		simExecute(t, st, owner.priv, &Tx{Type: TxUndelegate, Validator: d.Validator, Amount: simRandomAmount(rng, d.Amount)}, blockTime, nil)
	case 3: // fund the reward pool from treasury
		liquid := st.Liquid(AddressFromPublicKey(treasury.Public().(ed25519.PublicKey)))
		if isZeroAmount(liquid) {
			return
		}
		simExecute(t, st, treasury, &Tx{Type: TxFundRewards, Amount: simRandomAmount(rng, liquid)}, blockTime, nil)
	case 4: // permissionless validator creation
		from := actors[rng.Intn(len(actors))]
		if cmpAmount(st.Liquid(from.addr), st.Staking.Params.MinSelfBond) < 0 {
			return
		}
		cons := simKey(100000 + int(height)*31 + rng.Intn(31))
		pub := cons.Public().(ed25519.PublicKey)
		simExecute(t, st, from.priv, &Tx{
			Type:            TxCreateValidator,
			ValidatorPubKey: base64.StdEncoding.EncodeToString(pub),
			Moniker:         fmt.Sprintf("sim-%d-%d", height, rng.Intn(10000)),
			CommissionBps:   500,
			Amount:          st.Staking.Params.MinSelfBond,
		}, blockTime, cons)
	case 5: // unjail a jailed validator operated by treasury
		treasuryAddr := AddressFromPublicKey(treasury.Public().(ed25519.PublicKey))
		for _, id := range ids {
			v := st.Staking.Validators[id]
			if v.Status == StatusJailed && v.Operator == treasuryAddr {
				simExecute(t, st, treasury, &Tx{Type: TxUnjail, Validator: id, Amount: "0"}, blockTime, nil)
				return
			}
		}
	case 6: // operator adds to a validator self bond
		treasuryAddr := AddressFromPublicKey(treasury.Public().(ed25519.PublicKey))
		liquid := st.Liquid(treasuryAddr)
		if isZeroAmount(liquid) {
			return
		}
		id := ids[rng.Intn(len(ids))]
		v := st.Staking.Validators[id]
		if v.Operator != treasuryAddr || v.Status == StatusTombstoned {
			return
		}
		simExecute(t, st, treasury, &Tx{Type: TxDelegate, Validator: id, Amount: simRandomAmount(rng, liquid)}, blockTime, nil)
	case 7: // no-op: let the epoch and downtime paths run
	}
}

func runPoSSimulation(t *testing.T, seed int64, validators, blocks int) string {
	t.Helper()
	rng := rand.New(rand.NewSource(seed))
	params := testParams()
	params.MaxValidators = validators
	params.EpochBlocks = 3
	params.UnbondingSeconds = 200
	params.EvidenceMaxAgeSeconds = 200
	params.JailSeconds = 50
	params.DowntimeWindowBlocks = 20
	params.MaxDowntimeBlocks = 5
	f := newStakingFixture(t, validators, params)
	st := f.state
	treasury := f.treasury
	actors := make([]simActor, 12)
	for i := range actors {
		actors[i] = simActorAt(i)
	}
	blockTime := st.LastBlockTime + 1
	st.Height = 2
	st.LastBlockTime = blockTime
	treasuryAddr := AddressFromPublicKey(treasury.Public().(ed25519.PublicKey))
	for _, a := range actors {
		res := simExecute(t, st, treasury, &Tx{Type: TxTransfer, To: a.addr, Amount: "100000000000"}, blockTime, nil)
		if res.Code != CodeOK {
			t.Fatalf("fund actor: code %d: %s", res.Code, res.Log)
		}
	}
	if err := st.CheckInvariants(); err != nil {
		t.Fatalf("funding broke invariants: %v", err)
	}

	for h := int64(3); h <= int64(blocks)+2; h++ {
		st.Height = h
		blockTime += 5
		st.LastBlockTime = blockTime

		participation := map[string]bool{}
		activeIDs := make([]string, 0, len(st.Staking.ActivePower))
		for id := range st.Staking.ActivePower {
			activeIDs = append(activeIDs, id)
		}
		sort.Strings(activeIDs)
		for _, id := range activeIDs {
			participation[id] = rng.Intn(100) < 95
		}
		st.ProcessDowntime(h, participation, blockTime)

		if rng.Intn(100) < 3 {
			ids := simSortedValidatorIDs(st)
			if len(ids) > 0 {
				id := ids[rng.Intn(len(ids))]
				height := h - int64(rng.Intn(5))
				if height < 1 {
					height = 1
				}
				st.ProcessMisbehavior([]Evidence{{
					Type:             EvidenceDuplicateVote,
					Height:           height,
					Time:             blockTime - int64(rng.Intn(5)),
					ConsensusAddress: id,
				}}, h, blockTime)
			}
		}

		for i := 0; i < 3; i++ {
			simRandomAction(t, st, rng, actors, treasury, h, blockTime)
		}
		st.EndBlockStaking(h, blockTime)
		if err := st.CheckInvariants(); err != nil {
			t.Fatalf("seed %d height %d: %v", seed, h, err)
		}
		if h%25 == 0 {
			b, err := st.CanonicalJSON()
			if err != nil {
				t.Fatal(err)
			}
			restored, err := decodeState(b)
			if err != nil {
				t.Fatalf("seed %d height %d restart: %v", seed, h, err)
			}
			if restored.HashHex() != st.HashHex() {
				t.Fatalf("seed %d height %d restart changed state hash", seed, h)
			}
		}
	}
	if isZeroAmount(st.Liquid(treasuryAddr)) && len(st.Staking.ActiveSet) == 0 {
		t.Fatal("simulation reached a degenerate state without any liquid treasury or active validator")
	}
	return st.HashHex()
}

func TestDeterministicPoSSimulation(t *testing.T) {
	for seed := int64(1); seed <= 20; seed++ {
		seed := seed
		t.Run(fmt.Sprintf("seed_%02d", seed), func(t *testing.T) {
			first := runPoSSimulation(t, seed, 16, 150)
			second := runPoSSimulation(t, seed, 16, 150)
			if first != second {
				t.Fatalf("same seed produced different state hashes: %s vs %s", first, second)
			}
		})
	}
}

func TestPoSSimulationLargeValidatorSet(t *testing.T) {
	for _, tc := range []struct {
		validators int
		blocks     int
	}{{64, 60}, {200, 60}, {1000, 20}} {
		n, blocks := tc.validators, tc.blocks
		t.Run(fmt.Sprintf("%d_validators", n), func(t *testing.T) {
			first := runPoSSimulation(t, 99, n, blocks)
			second := runPoSSimulation(t, 99, n, blocks)
			if first != second {
				t.Fatalf("large-set simulation is not deterministic: %s vs %s", first, second)
			}
		})
	}
}

func TestSimulationRejectsMaliciousTransactions(t *testing.T) {
	params := testParams()
	params.MaxValidators = 8
	f := newStakingFixture(t, 4, params)
	st := f.state
	blockTime := st.LastBlockTime + 1
	st.Height = 2
	st.LastBlockTime = blockTime
	actor := simActorAt(0)
	other := simActorAt(1)
	if res := simExecute(t, st, f.treasury, &Tx{Type: TxTransfer, To: actor.addr, Amount: "100000000000"}, blockTime, nil); res.Code != CodeOK {
		t.Fatalf("fund actor: code %d: %s", res.Code, res.Log)
	}
	before := st.HashHex()
	reject := func(name string, signed *SignedTx) {
		t.Helper()
		if res := simApply(t, st, signed, blockTime); res.Code == CodeOK {
			t.Fatalf("%s was accepted", name)
		}
	}

	// Wrong chain identity.
	wrongChain := &Tx{
		Type: TxTransfer, ChainID: "svc-local-other-1", Sender: actor.addr,
		PubKey: base64.StdEncoding.EncodeToString(actor.priv.Public().(ed25519.PublicKey)),
		Nonce:  st.Nonce(actor.addr), To: other.addr, Amount: "1", Fee: "0",
	}
	wrongSigned, err := SignTx(wrongChain, actor.priv)
	if err != nil {
		t.Fatal(err)
	}
	reject("wrong chain id", wrongSigned)

	reject("overspend", simSign(t, st, actor.priv, &Tx{Type: TxTransfer, To: other.addr, Amount: "999999999999999999999999"}, nil))
	reject("nonzero fee", simSign(t, st, actor.priv, &Tx{Type: TxTransfer, To: other.addr, Amount: "1", Fee: "1"}, nil))
	reject("below-min delegation", simSign(t, st, actor.priv, &Tx{Type: TxDelegate, Validator: f.validatorIDs[0], Amount: "1"}, nil))

	// Reuse an existing consensus key. The registration proof is valid, but the
	// validator address is already registered.
	existing := stakingTestKeyN(20)
	dup := &Tx{
		Type: TxCreateValidator, ValidatorPubKey: base64.StdEncoding.EncodeToString(existing.Public().(ed25519.PublicKey)),
		Moniker: "duplicate", CommissionBps: 500, Amount: params.MinSelfBond,
	}
	reject("duplicate consensus key", simSign(t, st, actor.priv, dup, existing))

	// A valid proof for key A presented as key B must fail signature verification.
	consA, consB := simKey(90001), simKey(90002)
	forged := &Tx{
		Type: TxCreateValidator, ValidatorPubKey: base64.StdEncoding.EncodeToString(consA.Public().(ed25519.PublicKey)),
		Moniker: "forged", CommissionBps: 500, Amount: params.MinSelfBond,
	}
	if err := SignConsensusRegistration(forged, consA); err != nil {
		t.Fatal(err)
	}
	forged.ValidatorPubKey = base64.StdEncoding.EncodeToString(consB.Public().(ed25519.PublicKey))
	reject("forged consensus registration", simSign(t, st, actor.priv, forged, nil))

	if after := st.HashHex(); after != before {
		t.Fatalf("rejected transactions mutated state: %s -> %s", before, after)
	}

	// A valid transaction commits once; replaying the same signed bytes fails
	// on the nonce and must not move funds.
	valid := simSign(t, st, actor.priv, &Tx{Type: TxTransfer, To: other.addr, Amount: "1"}, nil)
	if res := simApply(t, st, valid, blockTime); res.Code != CodeOK {
		t.Fatalf("valid transfer: code %d: %s", res.Code, res.Log)
	}
	afterFirst := st.HashHex()
	if res := simApply(t, st, valid, blockTime); res.Code == CodeOK {
		t.Fatal("replayed transaction was accepted")
	}
	if afterReplay := st.HashHex(); afterReplay != afterFirst {
		t.Fatalf("rejected replay mutated state: %s -> %s", afterFirst, afterReplay)
	}
	if err := st.CheckCommittedInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestSimulationEquivocationIsSlashedOnce(t *testing.T) {
	params := testParams()
	params.MaxValidators = 4
	f := newStakingFixture(t, 4, params)
	st := f.state
	blockTime := st.LastBlockTime + 1
	st.Height = 2
	st.LastBlockTime = blockTime
	id := f.validatorIDs[0]
	ev := Evidence{Type: EvidenceDuplicateVote, Height: 1, Time: blockTime, ConsensusAddress: id}

	events := st.ProcessMisbehavior([]Evidence{ev}, 2, blockTime)
	if len(events) == 0 || events[0].Type != "slash" {
		t.Fatalf("equivocation was not slashed: %+v", events)
	}
	burned := st.Staking.Burned
	if st.Staking.Validators[id].Status != StatusTombstoned {
		t.Fatalf("equivocating validator status = %q, want tombstoned", st.Staking.Validators[id].Status)
	}

	// The same evidence must be idempotent and must not slash twice.
	events = st.ProcessMisbehavior([]Evidence{ev}, 3, blockTime+1)
	for _, e := range events {
		if e.Type == "slash" {
			t.Fatalf("duplicate evidence produced another slash: %+v", e)
		}
	}
	if st.Staking.Burned != burned {
		t.Fatalf("duplicate evidence changed burned total: %s -> %s", burned, st.Staking.Burned)
	}
	if err := st.CheckCommittedInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestSimulationStateRoundTrip(t *testing.T) {
	params := testParams()
	params.MaxValidators = 4
	f := newStakingFixture(t, 4, params)
	st := f.state
	blockTime := st.LastBlockTime + 1
	st.Height = 2
	st.LastBlockTime = blockTime
	if res := simExecute(t, st, f.treasury, &Tx{Type: TxTransfer, To: simActorAt(0).addr, Amount: "100000000000"}, blockTime, nil); res.Code != CodeOK {
		t.Fatalf("fund actor: code %d: %s", res.Code, res.Log)
	}
	before := st.HashHex()
	b, err := st.CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := decodeState(b)
	if err != nil {
		t.Fatal(err)
	}
	if restored.HashHex() != before {
		t.Fatalf("state round-trip changed hash: %s -> %s", before, restored.HashHex())
	}
	if err := restored.CheckCommittedInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestSimulationStateMigrationIsDeterministic(t *testing.T) {
	params := testParams()
	params.MaxValidators = 4
	f := newStakingFixture(t, 2, params)
	st := f.state
	blockTime := st.LastBlockTime + 1
	st.Height = 2
	st.LastBlockTime = blockTime
	if res := simExecute(t, st, f.treasury, &Tx{Type: TxUndelegate, Validator: f.validatorIDs[0], Amount: "10000000"}, blockTime, nil); res.Code != CodeOK {
		t.Fatalf("create unbonding entry: code %d: %s", res.Code, res.Log)
	}
	st.EndBlockStaking(st.Height, blockTime)
	b, err := st.CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	raw["schema_version"] = json.RawMessage("1")
	var staking map[string]json.RawMessage
	if err := json.Unmarshal(raw["staking"], &staking); err != nil {
		t.Fatal(err)
	}
	var entries []map[string]json.RawMessage
	if err := json.Unmarshal(staking["unbonding"], &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("expected an unbonding entry")
	}
	for _, e := range entries {
		delete(e, "creation_height")
	}
	staking["unbonding"], _ = json.Marshal(entries)
	raw["staking"], _ = json.Marshal(staking)
	v1, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	out1, to1, err := MigrateStateBytes(v1)
	if err != nil {
		t.Fatal(err)
	}
	out2, to2, err := MigrateStateBytes(v1)
	if err != nil {
		t.Fatal(err)
	}
	if to1 != SchemaVersion || to2 != SchemaVersion || !bytes.Equal(out1, out2) {
		t.Fatalf("migration is not deterministic: versions %d/%d equal=%v", to1, to2, bytes.Equal(out1, out2))
	}
	migrated, err := decodeState(out1)
	if err != nil {
		t.Fatal(err)
	}
	if len(migrated.Staking.Unbonding) != 1 || migrated.Staking.Unbonding[0].CreationHeight != 1 {
		t.Fatalf("migrated unbonding entry = %+v, want creation_height 1", migrated.Staking.Unbonding)
	}
	if err := migrated.CheckCommittedInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestAcceleratedPoSSimulationLongRun(t *testing.T) {
	first := runPoSSimulation(t, 777, 64, 1000)
	second := runPoSSimulation(t, 777, 64, 1000)
	if first != second {
		t.Fatalf("long run is not deterministic: %s vs %s", first, second)
	}
}
