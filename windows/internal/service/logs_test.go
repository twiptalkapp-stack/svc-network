package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTailFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "node.log")
	var b strings.Builder
	for i := 0; i < 100; i++ {
		b.WriteString("line-")
		b.WriteString(string(rune('A' + i%26)))
		b.WriteByte('\n')
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	lines, truncated, err := tailFile(path, 5, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 5 {
		t.Fatalf("got %d lines", len(lines))
	}
	if !truncated {
		t.Fatal("expected truncated flag")
	}
	if lines[4] != "line-"+string(rune('A'+99%26)) {
		t.Fatalf("unexpected last line: %q", lines[4])
	}
}

func TestTailFileRedactsSecrets(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "node.log")
	content := "SVC_VALIDATOR_KEY_PASSPHRASE=hunter2\nheight=12\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	lines, _, err := tailFile(path, 10, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(lines, "\n")
	if strings.Contains(joined, "hunter2") {
		t.Fatalf("secret leaked: %s", joined)
	}
	if !strings.Contains(joined, "height=12") {
		t.Fatalf("benign line missing: %s", joined)
	}
}

func TestLatestNodeLog(t *testing.T) {
	dir := t.TempDir()
	older := filepath.Join(dir, "node-1.log")
	newer := filepath.Join(dir, "node-2.log")
	for _, p := range []string{older, newer} {
		if err := os.WriteFile(p, []byte("x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	if err := os.Chtimes(older, now.Add(-time.Hour), now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(newer, now, now); err != nil {
		t.Fatal(err)
	}
	got, err := latestNodeLog(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != newer {
		t.Fatalf("got %q, want %q", got, newer)
	}
}

func TestTruncateText(t *testing.T) {
	if got := truncateText("abc", 10); got != "abc" {
		t.Fatalf("unexpected truncation: %q", got)
	}
	if got := truncateText("abcdef", 3); !strings.Contains(got, "truncated") {
		t.Fatalf("expected truncation marker: %q", got)
	}
}
