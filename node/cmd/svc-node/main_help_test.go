package main

import (
	"strings"
	"testing"
)

func TestMainnetHelpListsEverySubcommand(t *testing.T) {
	for _, sub := range mainnetSubcommands {
		if !strings.Contains(usageText, sub) {
			t.Errorf("svc-node help does not mention mainnet subcommand %q", sub)
		}
	}
}

func TestMainnetUsageErrorListsEverySubcommand(t *testing.T) {
	err := mainnetUsage()
	if err == nil {
		t.Fatal("mainnetUsage returned no error")
	}
	for _, sub := range mainnetSubcommands {
		if !strings.Contains(err.Error(), sub) {
			t.Errorf("mainnet usage error does not mention subcommand %q: %v", sub, err)
		}
	}
}

func TestMainnetDispatchRejectsUnknownSubcommand(t *testing.T) {
	err := cmdMainnet([]string{"not-a-subcommand"})
	if err == nil {
		t.Fatal("unknown mainnet subcommand was accepted")
	}
	if !strings.Contains(err.Error(), "not-a-subcommand") {
		t.Fatalf("unknown subcommand error does not name the input: %v", err)
	}
}
