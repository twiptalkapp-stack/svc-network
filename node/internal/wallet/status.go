package wallet

import (
	"errors"
	"fmt"
	"os"
)

// State is a UI-friendly wallet state. It lets a client distinguish an empty
// wallet, a valid locked keystore, a wrong-network keystore and a corrupt file
// without displaying a fabricated address or balance.
type State string

const (
	StateEmpty        State = "empty"
	StateLocked       State = "locked"
	StateReady        State = "ready"
	StateWrongNetwork State = "wrong_network"
	StateCorrupt      State = "corrupt"
)

type Status struct {
	State   State       `json:"state"`
	Message string      `json:"message,omitempty"`
	Public  *PublicInfo `json:"public,omitempty"`
}

// Inspect reports the public state of a keystore path without decrypting it.
func Inspect(path string, expectedNetwork Network, expectedChainID string) Status {
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Status{State: StateEmpty, Message: "no wallet keystore is installed"}
		}
		return Status{State: StateCorrupt, Message: err.Error()}
	}
	k, err := Load(path)
	if err != nil {
		return Status{State: StateCorrupt, Message: err.Error()}
	}
	info := k.PublicInfo()
	if expectedNetwork != "" && k.Network != string(expectedNetwork) {
		return Status{State: StateWrongNetwork, Public: &info, Message: fmt.Sprintf("keystore is for network %q, expected %q", k.Network, expectedNetwork)}
	}
	if expectedChainID != "" && k.ChainID != expectedChainID {
		return Status{State: StateWrongNetwork, Public: &info, Message: fmt.Sprintf("keystore is for chain %q, expected %q", k.ChainID, expectedChainID)}
	}
	return Status{State: StateLocked, Public: &info, Message: "keystore is valid and locked; enter the passphrase to unlock"}
}

// Unlock decrypts a keystore and returns StateReady on success. A wrong
// passphrase returns StateLocked with a generic message; it never reveals key
// material.
func Unlock(path string, passphrase []byte, expectedNetwork Network, expectedChainID string) Status {
	st := Inspect(path, expectedNetwork, expectedChainID)
	if st.State != StateLocked {
		return st
	}
	k, err := Load(path)
	if err != nil {
		return Status{State: StateCorrupt, Message: err.Error()}
	}
	if _, err := k.Decrypt(passphrase, expectedNetwork, expectedChainID); err != nil {
		return Status{State: StateLocked, Public: st.Public, Message: "cannot unlock wallet: wrong passphrase or tampered file"}
	}
	return Status{State: StateReady, Public: st.Public, Message: "wallet is unlocked"}
}
