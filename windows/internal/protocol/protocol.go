// Package protocol defines the versioned, length-prefixed JSON contract used
// between the SVC validator dashboard and the local background service.
//
// The transport is deliberately dumb: a 4-byte big-endian length followed by a
// UTF-8 JSON document. Both sides enforce a hard size limit so a compromised or
// buggy peer cannot exhaust service memory.
package protocol

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

const (
	// Version is the wire protocol version. It is independent of the status
	// schema version.
	Version = 1

	// MaxMessageBytes is the largest accepted frame, including the JSON body.
	MaxMessageBytes = 1 << 20
)

// Operation names. These are the only operations the service accepts.
const (
	OpHello       = "hello"
	OpStatus      = "status"
	OpStart       = "start"
	OpStop        = "stop"
	OpLogs        = "logs"
	OpDiagnostics = "diagnostics"
	OpSettingsGet = "settings.get"
	OpSettingsSet = "settings.set"
	OpConsentGet  = "consent.get"
	OpConsentSet  = "consent.set"
	OpProvision   = "provision.devnet"
)

// Error codes returned by the service. They are stable identifiers; the
// human-readable Message may change.
const (
	CodeInvalidRequest     = "invalid_request"
	CodeNotConfigured      = "not_configured"
	CodeMainnetLocked      = "mainnet_locked"
	CodeAlreadyRunning     = "already_running"
	CodeNotRunning         = "not_running"
	CodeBinaryMissing      = "binary_missing"
	CodeNotInitialized     = "not_initialized"
	CodeAlreadyInitialized = "already_initialized"
	CodeTimeout            = "timeout"
	CodeInternal           = "internal"
)

// Request is a single dashboard-to-service call.
type Request struct {
	Version int             `json:"v"`
	ID      string          `json:"id"`
	Op      string          `json:"op"`
	Args    json.RawMessage `json:"args,omitempty"`
}

// Response is the service reply to exactly one Request.
type Response struct {
	Version int             `json:"v"`
	ID      string          `json:"id"`
	OK      bool            `json:"ok"`
	Error   *Error          `json:"error,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
}

// Error is a structured, non-sensitive failure. Callers must not place
// secrets, file contents or raw command lines in Message.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// WriteFrame writes one length-prefixed JSON body.
func WriteFrame(w io.Writer, body []byte) error {
	if len(body) == 0 {
		return errors.New("protocol: empty frame")
	}
	if len(body) > MaxMessageBytes {
		return fmt.Errorf("protocol: frame too large (%d > %d)", len(body), MaxMessageBytes)
	}
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(body)))
	if _, err := w.Write(header[:]); err != nil {
		return err
	}
	_, err := w.Write(body)
	return err
}

// ReadFrame reads one length-prefixed JSON body.
func ReadFrame(r io.Reader) ([]byte, error) {
	var header [4]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(header[:])
	if n == 0 {
		return nil, errors.New("protocol: empty frame")
	}
	if n > MaxMessageBytes {
		return nil, fmt.Errorf("protocol: frame too large (%d > %d)", n, MaxMessageBytes)
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, err
	}
	return body, nil
}

// EncodeRequest marshals a request and checks the hard size limit.
func EncodeRequest(req Request) ([]byte, error) {
	if req.Version == 0 {
		req.Version = Version
	}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	if len(body) > MaxMessageBytes {
		return nil, fmt.Errorf("protocol: request too large (%d > %d)", len(body), MaxMessageBytes)
	}
	return body, nil
}

// DecodeRequest strictly decodes a request. Unknown top-level fields and
// unsupported versions are rejected rather than silently ignored.
func DecodeRequest(body []byte) (Request, error) {
	var req Request
	dec := json.NewDecoder(bytesReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return Request{}, fmt.Errorf("protocol: invalid request: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return Request{}, errors.New("protocol: trailing data after request")
	}
	if req.Version != Version {
		return Request{}, fmt.Errorf("protocol: unsupported version %d (want %d)", req.Version, Version)
	}
	if req.ID == "" {
		return Request{}, errors.New("protocol: missing request id")
	}
	if req.Op == "" {
		return Request{}, errors.New("protocol: missing operation")
	}
	return req, nil
}

// EncodeResponse marshals a response and checks the hard size limit.
func EncodeResponse(resp Response) ([]byte, error) {
	if resp.Version == 0 {
		resp.Version = Version
	}
	body, err := json.Marshal(resp)
	if err != nil {
		return nil, err
	}
	if len(body) > MaxMessageBytes {
		return nil, fmt.Errorf("protocol: response too large (%d > %d)", len(body), MaxMessageBytes)
	}
	return body, nil
}

// DecodeResponse strictly decodes a response.
func DecodeResponse(body []byte) (Response, error) {
	var resp Response
	dec := json.NewDecoder(bytesReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&resp); err != nil {
		return Response{}, fmt.Errorf("protocol: invalid response: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return Response{}, errors.New("protocol: trailing data after response")
	}
	if resp.Version != Version {
		return Response{}, fmt.Errorf("protocol: unsupported version %d (want %d)", resp.Version, Version)
	}
	return resp, nil
}

// OKResult builds a successful response with a JSON result.
func OKResult(id string, result any) Response {
	raw, err := json.Marshal(result)
	if err != nil {
		return Fail(id, CodeInternal, "cannot encode result")
	}
	return Response{Version: Version, ID: id, OK: true, Result: raw}
}

// Fail builds a failed response.
func Fail(id, code, message string) Response {
	return Response{Version: Version, ID: id, OK: false, Error: &Error{Code: code, Message: message}}
}

// bytesReader avoids importing bytes in the hot path signature while keeping
// DecodeRequest's input immutable.
func bytesReader(b []byte) io.Reader { return &sliceReader{b: b} }

type sliceReader struct {
	b []byte
	i int
}

func (r *sliceReader) Read(p []byte) (int, error) {
	if r.i >= len(r.b) {
		return 0, io.EOF
	}
	n := copy(p, r.b[r.i:])
	r.i += n
	return n, nil
}
