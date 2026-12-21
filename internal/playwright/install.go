// Package playwright keeps the embedded browser helpers on the same Chromium build.
package playwright

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const DefaultPackage = "playwright@1.66.1"

func Install(ctx context.Context, dir, pkg string, log io.Writer) error {
	run := func(name string, args ...string) error {
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Dir = dir
		cmd.Stderr = log
		cmd.Env = append(os.Environ(), "npm_config_loglevel=error")
		return cmd.Run()
	}
	if err := run("npm", "install", "--silent", "--no-progress", "--no-fund", "--no-audit", pkg); err != nil {
		return fmt.Errorf("npm install %s: %w", pkg, err)
	}
	bin := filepath.Join(dir, "node_modules", ".bin", "playwright")
	if runtime.GOOS == "windows" {
		bin += ".cmd"
	}
	if err := run(bin, "install", "chromium"); err != nil {
		return fmt.Errorf("playwright install chromium: %w", err)
	}
	return nil
}
