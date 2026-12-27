package home

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

const sourcesFile = "SOURCES.md"

// Project returns the folder that holds SOURCES.md: the current directory or,
// for a program called from elsewhere, the parent of its bin directory.
func Project() (string, error) {
	current, err := os.Getwd()
	if err != nil {
		return "", err
	}
	program, err := os.Executable()
	if err != nil {
		return "", err
	}
	if program, err = filepath.EvalSymlinks(program); err != nil {
		return "", err
	}
	parent := filepath.Dir(filepath.Dir(program))
	for _, dir := range []string{current, parent} {
		if _, err := os.Stat(Sources(dir)); err == nil {
			return dir, nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
	}
	return "", fmt.Errorf("no %s in %s or %s", sourcesFile, current, parent)
}

// Sources returns the list of acts inside a project folder.
func Sources(project string) string { return filepath.Join(project, sourcesFile) }

// Laws returns the folder with texts inside a project folder.
func Laws(project string) string { return filepath.Join(project, "laws") }

// Lock keeps a second rulaw-build out and returns a function that lets it in.
func Lock(dir string) (func() error, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(filepath.Join(dir, "build.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("another rulaw-build is working in %s", dir)
	}
	return file.Close, nil
}
