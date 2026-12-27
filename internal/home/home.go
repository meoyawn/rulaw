// Package home locates rulaw's data directory.
package home

import (
	"os"
	"path/filepath"
)

// Dir returns $RULAW_HOME or the per-user default.
func Dir() (string, error) {
	if dir := os.Getenv("RULAW_HOME"); dir != "" {
		return dir, nil
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "rulaw"), nil
}

// Database returns the knowledge base file inside a data directory.
func Database(dir string) string { return filepath.Join(dir, "rulaw.db") }
