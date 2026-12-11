package service

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/redact"
)

// tailFile returns the last n lines from at most maxBytes of a file. The
// truncated flag is true when older data was skipped.
func tailFile(path string, n, maxBytes int) ([]string, bool, error) {
	if n <= 0 {
		n = 50
	}
	if maxBytes <= 0 {
		maxBytes = 256 << 10
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, false, err
	}
	size := info.Size()
	start := int64(0)
	if size > int64(maxBytes) {
		start = size - int64(maxBytes)
	}
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return nil, false, err
	}
	b, err := io.ReadAll(io.LimitReader(f, int64(maxBytes)))
	if err != nil {
		return nil, false, err
	}
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	truncated := start > 0
	if len(lines) > n {
		lines = lines[len(lines)-n:]
		truncated = true
	}
	return redact.Lines(lines), truncated, nil
}

// latestNodeLog finds the newest node-*.log file in dir.
func latestNodeLog(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var candidates []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, "node-") && strings.HasSuffix(name, ".log") {
			candidates = append(candidates, filepath.Join(dir, name))
		}
	}
	if len(candidates) == 0 {
		return "", errors.New("no node log files found")
	}
	sort.Slice(candidates, func(i, j int) bool {
		si, _ := os.Stat(candidates[i])
		sj, _ := os.Stat(candidates[j])
		if si == nil || sj == nil {
			return candidates[i] < candidates[j]
		}
		return si.ModTime().Before(sj.ModTime())
	})
	return candidates[len(candidates)-1], nil
}

func truncateText(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n... (output truncated)"
}

// rotateLogs removes the oldest node-*.log files beyond keep. A missing
// directory is not an error. Rotation is best-effort; a failure to remove one
// old log must not stop the node from starting.
func rotateLogs(dir string, keep int) (int, error) {
	if keep < 1 {
		keep = 20
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	type logFile struct {
		path string
		mod  int64
	}
	var files []logFile
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, "node-") || !strings.HasSuffix(name, ".log") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, logFile{path: filepath.Join(dir, name), mod: info.ModTime().UnixNano()})
	}
	if len(files) <= keep {
		return 0, nil
	}
	sort.Slice(files, func(i, j int) bool { return files[i].mod < files[j].mod })
	removed := 0
	for _, f := range files[:len(files)-keep] {
		if err := os.Remove(f.path); err == nil {
			removed++
		}
	}
	return removed, nil
}
