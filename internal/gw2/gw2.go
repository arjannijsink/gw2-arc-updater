// Package gw2 finds and starts Guild Wars 2.
package gw2

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const ExeName = "Gw2-64.exe"

// ErrNotFound means no install was detected; ask the user for the exe.
var ErrNotFound = errors.New("Guild Wars 2 not found")

// Valid reports whether path points at an existing Gw2-64.exe.
func Valid(path string) bool {
	if !strings.EqualFold(filepath.Base(path), ExeName) {
		return false
	}
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

// Detect looks for Gw2-64.exe in the registry and the usual install folders.
func Detect() (string, error) {
	for _, p := range candidates() {
		if p == "" {
			continue
		}
		if !strings.EqualFold(filepath.Ext(p), ".exe") {
			p = filepath.Join(p, ExeName)
		}
		if Valid(p) {
			return p, nil
		}
	}
	return "", ErrNotFound
}

func commonDirs() []string {
	var dirs []string
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "ProgramW6432"} {
		if base := os.Getenv(env); base != "" {
			dirs = append(dirs,
				filepath.Join(base, "Guild Wars 2"),
				filepath.Join(base, "Steam", "steamapps", "common", "Guild Wars 2"),
			)
		}
	}
	for _, drive := range []string{`C:\`, `D:\`, `E:\`} {
		dirs = append(dirs,
			filepath.Join(drive, "Guild Wars 2"),
			filepath.Join(drive, "Games", "Guild Wars 2"),
			filepath.Join(drive, "SteamLibrary", "steamapps", "common", "Guild Wars 2"),
		)
	}
	return dirs
}

// Launch starts the game detached and returns once it is running.
func Launch(exe string, args []string) error {
	cmd := exec.Command(exe, args...)
	cmd.Dir = filepath.Dir(exe)
	return cmd.Start()
}
