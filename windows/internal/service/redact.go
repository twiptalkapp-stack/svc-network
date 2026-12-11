package service

import "github.com/twiptalkapp-stack/svc-network/windows/internal/redact"

func redactLines(lines []string) []string { return redact.Lines(lines) }
