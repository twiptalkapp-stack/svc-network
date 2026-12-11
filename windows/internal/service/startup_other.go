//go:build !windows

package service

func serviceStartType() string { return "unknown" }
