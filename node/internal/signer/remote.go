package signer

import (
	"bytes"
	"crypto/ed25519"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxSignerResponse = 1 << 20

// RemoteSigner talks to an independently operated signer over HTTPS. The
// remote side must bind each signature to the consensus position and expose
// its own watermark. A caller that restores an older local state cannot make
// the remote sign a regressed height.
type RemoteSigner struct {
	endpoint string
	pub      ed25519.PublicKey
	client   *http.Client
}

type wireRequest struct {
	Op        string `json:"op"`
	ChainID   string `json:"chain_id,omitempty"`
	Height    int64  `json:"height,omitempty"`
	Round     int32  `json:"round,omitempty"`
	Step      Step   `json:"step,omitempty"`
	SignBytes string `json:"sign_bytes,omitempty"`
}

type wireResponse struct {
	Signature string    `json:"signature,omitempty"`
	Watermark Watermark `json:"watermark"`
	Error     string    `json:"error,omitempty"`
}

func NewRemoteSigner(endpoint string, pub ed25519.PublicKey, client *http.Client, timeout time.Duration) (*RemoteSigner, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("remote signer endpoint: %w", err)
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && isLoopbackHost(u.Hostname())) {
		return nil, fmt.Errorf("remote signer endpoint must use https (http is allowed only on loopback for tests)")
	}
	if u.Host == "" || u.User != nil {
		return nil, fmt.Errorf("remote signer endpoint must be a bare https URL without credentials")
	}
	if len(pub) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("remote signer public key must be ed25519")
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	if client == nil {
		client = &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
			},
		}
	}
	return &RemoteSigner{endpoint: strings.TrimRight(endpoint, "/"), pub: append(ed25519.PublicKey(nil), pub...), client: client}, nil
}

func (s *RemoteSigner) PublicKey() (ed25519.PublicKey, error) { return s.pub, nil }
func (s *RemoteSigner) Mode() string                          { return "remote" }

func (s *RemoteSigner) Sign(msg []byte) ([]byte, error) {
	return nil, fmt.Errorf("%w: remote signer requires a consensus request", ErrState)
}

func (s *RemoteSigner) SignRequest(req Request) ([]byte, error) {
	body := wireRequest{
		Op: "sign", ChainID: req.ChainID, Height: req.Height, Round: req.Round, Step: req.Step,
		SignBytes: base64.StdEncoding.EncodeToString(req.SignBytes),
	}
	var resp wireResponse
	if err := s.post("/v1/sign", body, &resp); err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("remote signer: %s", resp.Error)
	}
	sig, err := base64.StdEncoding.DecodeString(resp.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return nil, fmt.Errorf("remote signer returned an invalid signature encoding")
	}
	if !ed25519.Verify(s.pub, req.SignBytes, sig) {
		return nil, fmt.Errorf("remote signer signature does not verify")
	}
	if compareHRS(resp.Watermark.Height, resp.Watermark.Round, resp.Watermark.Step, req.Height, req.Round, req.Step) != 0 {
		return nil, fmt.Errorf("remote signer watermark does not match the request")
	}
	return sig, nil
}

func (s *RemoteSigner) Watermark() (Watermark, error) {
	var resp wireResponse
	if err := s.get("/v1/watermark", &resp); err != nil {
		return Watermark{}, err
	}
	if resp.Error != "" {
		return Watermark{}, fmt.Errorf("remote signer: %s", resp.Error)
	}
	return resp.Watermark, nil
}

func (s *RemoteSigner) post(path string, body wireRequest, out *wireResponse) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, s.endpoint+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("remote signer: %w", err)
	}
	defer resp.Body.Close()
	return decodeSignerResponse(resp, out)
}

func (s *RemoteSigner) get(path string, out *wireResponse) error {
	req, err := http.NewRequest(http.MethodGet, s.endpoint+path, nil)
	if err != nil {
		return err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("remote signer: %w", err)
	}
	defer resp.Body.Close()
	return decodeSignerResponse(resp, out)
}

func decodeSignerResponse(resp *http.Response, out *wireResponse) error {
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("remote signer returned HTTP %d", resp.StatusCode)
	}
	dec := json.NewDecoder(io.LimitReader(resp.Body, maxSignerResponse))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return fmt.Errorf("decode remote signer response: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("unexpected trailing data from remote signer")
	}
	return nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
