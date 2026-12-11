package ledger

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/binary"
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

func simExecute(t *testing.T, st *State, priv ed25519.PrivateKey, tx *Tx, blockTime int64, consKey ed25519.PrivateKey) *Result {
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
	res, err := st.Execute(signed, blockTime)
	if err != nil {
		t.Fatalf("execute tx: %v", err)
	}
	return res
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
	first := runPoSSimulation(t, 99, 64, 60)
	second := runPoSSimulation(t, 99, 64, 60)
	if first != second {
		t.Fatalf("large-set simulation is not deterministic: %s vs %s", first, second)
	}
}
