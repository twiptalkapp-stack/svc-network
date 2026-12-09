package main

import (
	"os"
	"runtime"
	"testing"

	"github.com/twiptalkapp-stack/svc-network/node/internal/home"
)

func TestValidatorKeyStatus(t *testing.T) {
	dir := t.TempDir()
	if _, err := home.Init(home.InitOptions{
		Home: dir, Moniker: "key-test", ChainID: "svc-local-key-test-1",
		NetworkID: "svc-local-key-test-1", RPCPort: 31657, P2PPort: 31656, ABCIPort: 31658,
	}); err != nil {
		t.Fatal(err)
	}
	if err := cmdValidatorKey([]string{"status", "--home", dir}); err != nil {
		t.Fatalf("healthy key status failed: %v", err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(home.New(dir).ValidatorKeyFile(), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := cmdValidatorKey([]string{"status", "--home", dir}); err == nil {
			t.Fatal("group-readable validator key was accepted")
		}
	}
}
