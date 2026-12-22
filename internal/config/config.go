// Package config stores the launcher's settings in %APPDATA%\gw2-updater.
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type Config struct {
	// GamePath is the full path to Gw2-64.exe. Empty means auto-detect.
	GamePath string `json:"gamePath"`
	// LoadArcDPS updates and loads ArcDPS when true; when false the dll is
	// renamed so the game starts clean (useful right after a game patch).
	LoadArcDPS bool `json:"loadArcDPS"`
	// LaunchArgs are passed to Gw2-64.exe, e.g. ["-autologin"].
	LaunchArgs []string `json:"launchArgs"`
	// LastGameBuild and LastArcMD5 are the live game build and the
	// published ArcDPS md5 at the last start with ArcDPS. They are used to
	// warn when the game was patched but ArcDPS has not been updated yet.
	LastGameBuild int    `json:"lastGameBuild,omitempty"`
	LastArcMD5    string `json:"lastArcMD5,omitempty"`
	// LastArcStart is when that start happened (UTC).
	LastArcStart time.Time `json:"lastArcStart,omitzero"`
}

func Default() Config {
	return Config{LoadArcDPS: true}
}

// Path is where the config file lives.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "gw2-updater", "config.json"), nil
}

// Load reads the config, or returns defaults when there is none yet.
func Load() (Config, error) {
	c := Default()
	p, err := Path()
	if err != nil {
		return c, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	err = json.Unmarshal(b, &c)
	return c, err
}

func (c Config) Save() error {
	p, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o644)
}
