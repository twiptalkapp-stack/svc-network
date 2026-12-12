//go:build windows

// Command svc-validator-gui is the native Windows dashboard. Build it with
// -ldflags "-H windowsgui" so it opens without a console window.
package main

import (
	"os"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/ipc"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/winapp"
)

const version = "0.1.0"

func main() {
	if err := winapp.Run(winapp.Options{PipeName: ipc.PipeName, Version: version}); err != nil {
		winapp.ShowError("SVC Validator", err.Error())
		os.Exit(1)
	}
}
