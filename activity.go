package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func classifyLog(line string) (string, string) {
	t := strings.ToLower(line)
	level, category := "INFO", "Agent"
	switch {
	case strings.Contains(t, "remote") && !strings.Contains(t, "agent running"):
		category = "Verification"
	case strings.Contains(t, "recovery") || strings.Contains(t, "retry"):
		category = "Recovery"
	case strings.Contains(t, "history") || strings.Contains(t, "settings") || strings.Contains(t, "preferences") || strings.Contains(t, "activity log"):
		category = "Application"
	}
	switch {
	case strings.Contains(t, "failed") || strings.Contains(t, "unexpected exit") || strings.Contains(t, "limit reached"):
		level = "ERROR"
	case strings.Contains(t, "timed out") || strings.Contains(t, "expired") || strings.Contains(t, "scheduled") || strings.Contains(t, "canceled"):
		level = "WARN"
	case strings.Contains(t, "remote access: verified") || strings.Contains(t, "agent running"):
		level = "SUCCESS"
	}
	return level, category
}
func filterLog(data, query, level, category string) string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(data, "\r\n", "\n"), "\n") {
		if line == "" {
			continue
		}
		l, c := classifyLog(line)
		if (level == "All" || level == l) && (category == "All" || category == c) && strings.Contains(strings.ToLower(line), strings.ToLower(query)) {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\r\n")
}
func appendActivity(path, line string, limit int64, backups int) error {
	if st, e := os.Stat(path); e == nil && st.Size() > 0 && st.Size()+int64(len(line)) > limit {
		for i := backups; i >= 1; i-- {
			dst := fmt.Sprintf("%s.%d", path, i)
			src := path
			if i > 1 {
				src = fmt.Sprintf("%s.%d", path, i-1)
			}
			if _, e := os.Stat(src); os.IsNotExist(e) {
				continue
			} else if e != nil {
				return e
			}
			if e := os.Remove(dst); e != nil && !os.IsNotExist(e) {
				return e
			}
			if e := os.Rename(src, dst); e != nil {
				return e
			}
		}
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = f.WriteString(line)
	ce := f.Close()
	if e != nil {
		return e
	}
	return ce
}
func clearActivity(path string) error {
	for i := 1; i <= 20; i++ {
		if e := os.Remove(fmt.Sprintf("%s.%d", path, i)); e != nil && !os.IsNotExist(e) {
			return e
		}
	}
	return os.WriteFile(path, nil, 0600)
}
func logPath(dir string) string { return filepath.Join(dir, "activity.log") }
