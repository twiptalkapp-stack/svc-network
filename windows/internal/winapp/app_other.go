//go:build !windows

// Package winapp provides the native Windows dashboard. On other platforms it
// is a stub so the module still builds and the core packages stay testable.
package winapp

import "errors"

// Options configures the dashboard window.
type Options struct {
	PipeName string
	Version  string
}

// Run is unavailable outside Windows.
func Run(opts Options) error {
	return errors.New("winapp: the dashboard is only available on Windows")
}

// ShowError is a no-op outside Windows.
func ShowError(title, msg string) {}
