package main

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type rpcClient struct {
	url string
	hc  *http.Client
}

func newRPC(raw string) *rpcClient {
	u := strings.TrimSpace(raw)
	u = strings.TrimPrefix(u, "tcp://")
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		u = "http://" + u
	}
	return &rpcClient{url: strings.TrimRight(u, "/"), hc: &http.Client{Timeout: 15 * time.Second}}
}

func (c *rpcClient) call(method string, params any, out any) error {
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  params,
	})
	if err != nil {
		return err
	}
	resp, err := c.hc.Post(c.url, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("rpc %s: %w", method, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	var envelope struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
			Data    string `json:"data"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return fmt.Errorf("rpc %s: invalid response: %w", method, err)
	}
	if envelope.Error != nil {
		return fmt.Errorf("rpc %s: %s (%d) %s", method, envelope.Error.Message, envelope.Error.Code, envelope.Error.Data)
	}
	if out != nil {
		if err := json.Unmarshal(envelope.Result, out); err != nil {
			return fmt.Errorf("rpc %s: decode result: %w", method, err)
		}
	}
	return nil
}

type broadcastResult struct {
	CheckTx struct {
		Code uint32 `json:"code"`
		Log  string `json:"log"`
	} `json:"check_tx"`
	TxResult struct {
		Code uint32 `json:"code"`
		Log  string `json:"log"`
	} `json:"tx_result"`
	Hash   string `json:"hash"`
	Height string `json:"height"`
}

func (c *rpcClient) broadcastCommit(rawTx []byte) (*broadcastResult, error) {
	var out broadcastResult
	if err := c.call("broadcast_tx_commit", map[string]any{"tx": base64.StdEncoding.EncodeToString(rawTx)}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type abciQueryResult struct {
	Response struct {
		Code   uint32 `json:"code"`
		Log    string `json:"log"`
		Value  string `json:"value"`
		Height string `json:"height"`
	} `json:"response"`
}

func (c *rpcClient) abciQuery(path string, data []byte) (uint32, []byte, int64, string, error) {
	params := map[string]any{"path": path, "height": "0"}
	if len(data) > 0 {
		params["data"] = hex.EncodeToString(data)
	}
	var out abciQueryResult
	if err := c.call("abci_query", params, &out); err != nil {
		return 0, nil, 0, "", err
	}
	var value []byte
	if out.Response.Value != "" {
		b, err := base64.StdEncoding.DecodeString(out.Response.Value)
		if err != nil {
			return 0, nil, 0, "", fmt.Errorf("decode query value: %w", err)
		}
		value = b
	}
	var height int64
	fmt.Sscanf(out.Response.Height, "%d", &height)
	return out.Response.Code, value, height, out.Response.Log, nil
}

func (c *rpcClient) queryJSON(path string, data []byte) (map[string]any, error) {
	code, value, _, log, err := c.abciQuery(path, data)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("query %s failed: %s", path, log)
	}
	var m map[string]any
	if err := json.Unmarshal(value, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// chainID returns the chain ID the endpoint reports in its node info, so a
// caller can confirm it is about to talk to the network it intends to use.
func (c *rpcClient) chainID() (string, error) {
	st, err := c.status()
	if err != nil {
		return "", err
	}
	info, _ := st["node_info"].(map[string]any)
	network, _ := info["network"].(string)
	if strings.TrimSpace(network) == "" {
		return "", fmt.Errorf("endpoint reported no chain id in node_info.network")
	}
	return network, nil
}

func (c *rpcClient) status() (map[string]any, error) {
	var out map[string]any
	err := c.call("status", map[string]any{}, &out)
	return out, err
}

func (c *rpcClient) netInfo() (map[string]any, error) {
	var out map[string]any
	err := c.call("net_info", map[string]any{}, &out)
	return out, err
}

func (c *rpcClient) commit(height int64) (map[string]any, error) {
	var out map[string]any
	err := c.call("commit", map[string]any{"height": fmt.Sprintf("%d", height)}, &out)
	return out, err
}

func (c *rpcClient) genesis() (map[string]any, error) {
	var out map[string]any
	err := c.call("genesis", map[string]any{}, &out)
	return out, err
}
