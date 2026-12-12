//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "svc-validator-service is only available on Windows")
	os.Exit(1)
}
