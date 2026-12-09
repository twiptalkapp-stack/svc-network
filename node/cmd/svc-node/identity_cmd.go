package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/twiptalkapp-stack/svc-network/node/internal/home"
	"github.com/twiptalkapp-stack/svc-network/node/internal/ledger"
)

type nodeIdentity struct {
	SchemaVersion    int    `json:"schema_version"`
	Moniker          string `json:"moniker"`
	ChainID          string `json:"chain_id"`
	NetworkID        string `json:"network_id"`
	NodeID           string `json:"node_id"`
	ValidatorAddress string `json:"validator_address"`
	ValidatorPubKey  string `json:"validator_pubkey"`
	P2PListen        string `json:"p2p_listen"`
	P2PPort          int    `json:"p2p_port"`
	RPCPort          int    `json:"rpc_port"`
	ABCIPort         int    `json:"abci_port"`
	PublicEndpoint   string `json:"public_endpoint,omitempty"`
}

// cmdIdentity prints only public node identity data. It never reads or prints
// private key material. The coordinator uses this to assemble one genesis.
func cmdIdentity(args []string) error {
	fs := newFlagSet("identity")
	homeDir := fs.String("home", "", "node home directory (required)")
	publicHost := fs.String("public-host", "", "optional public host/port for the p2p endpoint, e.g. 203.0.113.10:26656")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *homeDir == "" {
		return fmt.Errorf("--home is required")
	}
	meta, err := home.LoadMeta(*homeDir)
	if err != nil {
		return err
	}
	nodeID, err := home.NodeID(*homeDir)
	if err != nil {
		return err
	}
	pub, err := home.ValidatorPubKeyB64(*homeDir)
	if err != nil {
		return err
	}
	addr, err := ledger.ConsensusAddressFromB64(pub)
	if err != nil {
		return err
	}
	listen := ""
	if b, err := os.ReadFile(home.New(*homeDir).ConfigFile()); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "laddr =") && strings.Contains(line, fmt.Sprintf(":%d", meta.P2PPort)) {
				listen = strings.Trim(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "laddr =")), `"`)
				break
			}
		}
	}
	return printJSON(nodeIdentity{
		SchemaVersion: 1, Moniker: meta.Moniker, ChainID: meta.ChainID,
		NetworkID: meta.NetworkID, NodeID: nodeID,
		ValidatorAddress: addr, ValidatorPubKey: pub,
		P2PListen: listen, P2PPort: meta.P2PPort,
		RPCPort: meta.RPCPort, ABCIPort: meta.ABCIPort,
		PublicEndpoint: *publicHost,
	})
}
