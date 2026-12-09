package main

import "fmt"

func cmdQuery(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("query needs a subcommand: balance, account, allocation, supply, network, validators, validator, delegations, unbonding, staking-params")
	}
	sub := args[0]
	fs := newFlagSet("query " + sub)
	rpcURL := fs.String("rpc", "tcp://127.0.0.1:27657", "RPC endpoint")
	address := fs.String("address", "", "SVC address")
	id := fs.String("id", "", "allocation id")
	validator := fs.String("validator", "", "validator consensus address (uppercase hex)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	client := newRPC(*rpcURL)
	var path string
	var data []byte
	switch sub {
	case "balance":
		if *address == "" {
			return fmt.Errorf("--address is required")
		}
		path, data = "/balance", []byte(*address)
	case "account":
		if *address == "" {
			return fmt.Errorf("--address is required")
		}
		path, data = "/account", []byte(*address)
	case "allocation":
		if *id == "" {
			return fmt.Errorf("--id is required")
		}
		path, data = "/allocation", []byte(*id)
	case "supply":
		path = "/supply"
	case "network":
		path = "/network"
	case "validators":
		path = "/staking"
	case "validator":
		if *validator == "" {
			return fmt.Errorf("--validator is required")
		}
		path, data = "/staking/validator", []byte(*validator)
	case "delegations":
		path, data = "/staking/delegations", []byte(*address)
	case "unbonding":
		path = "/staking/unbonding"
	case "staking-params":
		path = "/staking/params"
	default:
		return fmt.Errorf("unknown query subcommand %q", sub)
	}
	out, err := client.queryJSON(path, data)
	if err != nil {
		return err
	}
	return printJSON(out)
}

func cmdStatus(args []string) error {
	fs := newFlagSet("status")
	rpcURL := fs.String("rpc", "tcp://127.0.0.1:27657", "RPC endpoint")
	if err := fs.Parse(args); err != nil {
		return err
	}
	client := newRPC(*rpcURL)
	st, err := client.status()
	if err != nil {
		return err
	}
	nodeInfo, _ := st["node_info"].(map[string]any)
	syncInfo, _ := st["sync_info"].(map[string]any)
	valInfo, _ := st["validator_info"].(map[string]any)
	return printJSON(map[string]any{
		"node_info":      nodeInfo,
		"sync_info":      syncInfo,
		"validator_info": valInfo,
	})
}
