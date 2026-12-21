//go:build !windows

package playwright

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstall(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "node_modules", ".bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	for name, script := range map[string]string{
		filepath.Join(dir, "npm"):        `echo "$@" >&2`,
		filepath.Join(bin, "playwright"): `echo "$@" >&2; exit 1`,
	} {
		if err := os.WriteFile(name, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var log bytes.Buffer
	err := Install(t.Context(), dir, "playwright@fixture", &log)
	if err == nil || !strings.Contains(err.Error(), "playwright install chromium") || !strings.HasSuffix(log.String(), "playwright@fixture\ninstall chromium\n") {
		t.Fatalf("log = %q, err = %v", log.String(), err)
	}
}
