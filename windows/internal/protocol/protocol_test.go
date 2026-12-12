package protocol

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"testing"
)

func TestFrameRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	body := []byte(`{"hello":"world"}`)
	if err := WriteFrame(&buf, body); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFrame(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, body) {
		t.Fatalf("got %q want %q", got, body)
	}
}

func TestFrameRejectsOversize(t *testing.T) {
	var buf bytes.Buffer
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], MaxMessageBytes+1)
	buf.Write(header[:])
	if _, err := ReadFrame(&buf); err == nil {
		t.Fatal("expected oversize frame to be rejected")
	}
}

func TestFrameRejectsEmpty(t *testing.T) {
	var buf bytes.Buffer
	var header [4]byte
	buf.Write(header[:])
	if _, err := ReadFrame(&buf); err == nil {
		t.Fatal("expected empty frame to be rejected")
	}
}

func TestDecodeRequestRejectsUnknownField(t *testing.T) {
	body := []byte(`{"v":1,"id":"1","op":"status","surprise":true}`)
	if _, err := DecodeRequest(body); err == nil {
		t.Fatal("expected unknown field to be rejected")
	}
}

func TestDecodeRequestRejectsVersion(t *testing.T) {
	body := []byte(`{"v":2,"id":"1","op":"status"}`)
	if _, err := DecodeRequest(body); err == nil {
		t.Fatal("expected unsupported version to be rejected")
	}
}

func TestDecodeRequestRequiresIDAndOp(t *testing.T) {
	for _, body := range []string{
		`{"v":1,"op":"status"}`,
		`{"v":1,"id":"1"}`,
	} {
		if _, err := DecodeRequest([]byte(body)); err == nil {
			t.Fatalf("expected %s to be rejected", body)
		}
	}
}

func TestDecodeRequestRejectsTrailingData(t *testing.T) {
	body := []byte(`{"v":1,"id":"1","op":"status"}{"v":1,"id":"2","op":"status"}`)
	if _, err := DecodeRequest(body); err == nil {
		t.Fatal("expected trailing data to be rejected")
	}
}

func TestDecodeResponseRejectsTrailingData(t *testing.T) {
	body := []byte(`{"v":1,"id":"1","ok":true}{"v":1,"id":"2","ok":true}`)
	if _, err := DecodeResponse(body); err == nil {
		t.Fatal("expected trailing data to be rejected")
	}
}

func TestRequestResponseRoundTrip(t *testing.T) {
	raw, err := EncodeRequest(Request{ID: "abc", Op: OpStatus})
	if err != nil {
		t.Fatal(err)
	}
	req, err := DecodeRequest(raw)
	if err != nil {
		t.Fatal(err)
	}
	if req.ID != "abc" || req.Op != OpStatus {
		t.Fatalf("unexpected request: %+v", req)
	}
	respBody, err := EncodeResponse(OKResult("abc", map[string]string{"x": "y"}))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := DecodeResponse(respBody)
	if err != nil {
		t.Fatal(err)
	}
	if !resp.OK || resp.ID != "abc" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	var result map[string]string
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		t.Fatal(err)
	}
	if result["x"] != "y" {
		t.Fatalf("unexpected result: %+v", result)
	}
}
