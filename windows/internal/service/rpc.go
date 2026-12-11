package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/settings"
)

// ChainData is public consensus data from the node RPC. Every field is
// optional because a reachable RPC endpoint may omit a value; nil means
// unknown and is rendered as such.
type ChainData struct {
	ChainID          string
	Height           *int64
	CatchingUp       *bool
	LatestBlockTime  *string
	PeerCount        *int
	ValidatorAddress *string
}

// RPC is the read-only node status client.
type RPC interface {
	Status(ctx context.Context, endpoint string) (ChainData, error)
}

// HTTPRPC talks JSON-RPC to a loopback CometBFT endpoint.
type HTTPRPC struct {
	Client *http.Client
}

func (c *HTTPRPC) client() *http.Client {
	if c.Client != nil {
		return c.Client
	}
	return &http.Client{Timeout: 5 * time.Second}
}

func (c *HTTPRPC) Status(ctx context.Context, endpoint string) (ChainData, error) {
	if !settings.IsLoopbackEndpoint(endpoint) {
		return ChainData{}, errors.New("rpc endpoint is not loopback")
	}
	url := normalizeRPC(endpoint)

	var status struct {
		NodeInfo struct {
			Network string `json:"network"`
		} `json:"node_info"`
		SyncInfo struct {
			LatestBlockHeight *string `json:"latest_block_height"`
			CatchingUp        *bool   `json:"catching_up"`
			LatestBlockTime   *string `json:"latest_block_time"`
		} `json:"sync_info"`
		ValidatorInfo struct {
			Address string `json:"address"`
		} `json:"validator_info"`
	}
	if err := c.call(ctx, url, "status", &status); err != nil {
		return ChainData{}, err
	}
	data := ChainData{ChainID: status.NodeInfo.Network}
	if status.SyncInfo.LatestBlockHeight != nil {
		if h, err := strconv.ParseInt(*status.SyncInfo.LatestBlockHeight, 10, 64); err == nil {
			data.Height = &h
		}
	}
	data.CatchingUp = status.SyncInfo.CatchingUp
	data.LatestBlockTime = status.SyncInfo.LatestBlockTime
	if addr := strings.TrimSpace(status.ValidatorInfo.Address); addr != "" {
		data.ValidatorAddress = &addr
	}

	var netInfo struct {
		NPeers string `json:"n_peers"`
	}
	if err := c.call(ctx, url, "net_info", &netInfo); err == nil {
		if n, err := strconv.Atoi(strings.TrimSpace(netInfo.NPeers)); err == nil {
			data.PeerCount = &n
		}
	}
	return data, nil
}

func (c *HTTPRPC) call(ctx context.Context, url, method string, out any) error {
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  map[string]any{},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("rpc %s: http %d", method, resp.StatusCode)
	}
	var envelope struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return fmt.Errorf("rpc %s: invalid response: %w", method, err)
	}
	if envelope.Error != nil {
		return fmt.Errorf("rpc %s: %s (%d)", method, envelope.Error.Message, envelope.Error.Code)
	}
	if out != nil {
		if err := json.Unmarshal(envelope.Result, out); err != nil {
			return fmt.Errorf("rpc %s: decode result: %w", method, err)
		}
	}
	return nil
}

func normalizeRPC(raw string) string {
	u := strings.TrimSpace(raw)
	u = strings.TrimPrefix(u, "tcp://")
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		u = "http://" + u
	}
	return strings.TrimRight(u, "/")
}
