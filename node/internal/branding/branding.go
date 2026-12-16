// Package branding holds the SVC product identity shared by command-line
// surfaces. Artwork lives once in assets/brand; this package carries only the
// wordmark text, the exact tagline and a terminal-safe colour treatment.
package branding

import (
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

const (
	Name    = "SVC"
	Tagline = "INDEPENDENT. PERMISSIONLESS. VERIFIABLE."

	DeepNavy = "#07152F"
	Cyan     = "#12DCEB"
	Blue     = "#087BFF"
)

const (
	ansiReset = "\x1b[0m"
	ansiCyan  = "\x1b[38;2;18;220;235m"
)

// ColorEnabled reports whether w can safely receive ANSI colour. It honours
// NO_COLOR and TERM=dumb so redirected output and logs stay plain.
func ColorEnabled(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" || strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}

// Banner writes the SVC wordmark and tagline. Output is plain text unless
// colour is enabled.
func Banner(w io.Writer) {
	if ColorEnabled(w) {
		fmt.Fprintf(w, "%s%s%s\n%s\n\n", ansiCyan, Name, ansiReset, Tagline)
		return
	}
	fmt.Fprintf(w, "%s\n%s\n\n", Name, Tagline)
}
