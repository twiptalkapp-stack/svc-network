package main

import "testing"

func TestSignerModeFromConfig(t *testing.T) {
	cases := []struct {
		name   string
		cfg    string
		mode   string
		remote bool
	}{
		{"default", "[priv_validator]\n", "local-file", false},
		{"empty laddr", "priv_validator_laddr = \"\"\n", "local-file", false},
		{"commented", "# priv_validator_laddr = \"tcp://127.0.0.1:26659\"\n", "local-file", false},
		{"tcp", "priv_validator_laddr = \"tcp://127.0.0.1:26659\"\n", "remote-socket", true},
		{"unix", "priv_validator_laddr = \"unix:///run/svc/signer.sock\"\n", "remote-socket", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mode, remote := signerModeFromConfig([]byte(tc.cfg))
			if mode != tc.mode || remote != tc.remote {
				t.Fatalf("got (%q, %v), want (%q, %v)", mode, remote, tc.mode, tc.remote)
			}
		})
	}
}
