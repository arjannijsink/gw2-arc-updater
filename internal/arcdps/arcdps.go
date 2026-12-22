// Package arcdps keeps the ArcDPS addon (d3d11.dll in the Guild Wars 2
// folder) up to date, and can switch it off for when a game patch breaks it.
package arcdps

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is where deltaconnected publishes the current build.
	DefaultBaseURL = "https://www.deltaconnected.com/arcdps/x64/"

	dllName      = "d3d11.dll"
	disabledName = "d3d11.dll.disabled"
	backupName   = "d3d11.dll.bak"
)

// Result says what Update did.
type Result int

const (
	UpToDate Result = iota
	Installed
	Updated
)

func (r Result) String() string {
	switch r {
	case Installed:
		return "ArcDPS installed"
	case Updated:
		return "ArcDPS updated"
	default:
		return "ArcDPS is up to date"
	}
}

// Manager works on one Guild Wars 2 install folder.
type Manager struct {
	GameDir string
	BaseURL string
	Client  *http.Client
}

// New returns a Manager for the folder that holds Gw2-64.exe.
func New(gameDir string) *Manager {
	return &Manager{
		GameDir: gameDir,
		BaseURL: DefaultBaseURL,
		Client:  &http.Client{Timeout: 60 * time.Second},
	}
}

func (m *Manager) path(name string) string { return filepath.Join(m.GameDir, name) }

// Enabled reports whether d3d11.dll is in place (so the game will load it).
func (m *Manager) Enabled() bool { return exists(m.path(dllName)) }

// Disable renames d3d11.dll so the game starts without ArcDPS.
func (m *Manager) Disable() error {
	if !exists(m.path(dllName)) {
		return nil
	}
	_ = os.Remove(m.path(disabledName))
	return os.Rename(m.path(dllName), m.path(disabledName))
}

// Enable puts a previously disabled d3d11.dll back.
func (m *Manager) Enable() error {
	if exists(m.path(dllName)) || !exists(m.path(disabledName)) {
		return nil
	}
	return os.Rename(m.path(disabledName), m.path(dllName))
}

// Update enables ArcDPS and downloads the latest build when the local
// d3d11.dll differs from the published checksum. The previous dll is kept
// as d3d11.dll.bak.
func (m *Manager) Update(ctx context.Context) (Result, error) {
	if err := m.Enable(); err != nil {
		return UpToDate, fmt.Errorf("enable ArcDPS: %w", err)
	}

	remote, err := m.RemoteMD5(ctx)
	if err != nil {
		return UpToDate, err
	}

	local, err := fileMD5(m.path(dllName))
	had := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return UpToDate, fmt.Errorf("read local d3d11.dll: %w", err)
	}
	if had && strings.EqualFold(local, remote) {
		return UpToDate, nil
	}

	tmp := m.path(dllName + ".download")
	defer os.Remove(tmp)
	if err := m.download(ctx, dllName, tmp); err != nil {
		return UpToDate, err
	}
	got, err := fileMD5(tmp)
	if err != nil {
		return UpToDate, err
	}
	if !strings.EqualFold(got, remote) {
		return UpToDate, fmt.Errorf("downloaded d3d11.dll checksum %s does not match %s", got, remote)
	}

	if had {
		_ = os.Remove(m.path(backupName))
		if err := os.Rename(m.path(dllName), m.path(backupName)); err != nil {
			return UpToDate, fmt.Errorf("back up old d3d11.dll (is the game still running?): %w", err)
		}
	}
	if err := os.Rename(tmp, m.path(dllName)); err != nil {
		return UpToDate, fmt.Errorf("install d3d11.dll: %w", err)
	}
	if had {
		return Updated, nil
	}
	return Installed, nil
}

// RemoteModified returns the Last-Modified time of the published
// d3d11.dll, or an error when the server doesn't send a usable one.
func (m *Manager) RemoteModified(ctx context.Context) (time.Time, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, m.BaseURL+dllName, nil)
	if err != nil {
		return time.Time{}, err
	}
	req.Header.Set("User-Agent", "gw2-updater")
	resp, err := m.Client.Do(req)
	if err != nil {
		return time.Time{}, err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return time.Time{}, fmt.Errorf("head %s: %s", dllName, resp.Status)
	}
	t, err := http.ParseTime(resp.Header.Get("Last-Modified"))
	if err != nil {
		return time.Time{}, fmt.Errorf("no usable Last-Modified for %s", dllName)
	}
	return t.UTC(), nil
}

// RemoteMD5 returns the md5 of the d3d11.dll that deltaconnected publishes now.
func (m *Manager) RemoteMD5(ctx context.Context) (string, error) {
	body, err := m.get(ctx, dllName+".md5sum")
	if err != nil {
		return "", err
	}
	defer body.Close()
	b, err := io.ReadAll(io.LimitReader(body, 1024))
	if err != nil {
		return "", err
	}
	fields := strings.Fields(string(b))
	if len(fields) == 0 || len(fields[0]) != 32 {
		return "", fmt.Errorf("unexpected md5sum file: %q", string(b))
	}
	return fields[0], nil
}

func (m *Manager) download(ctx context.Context, name, dest string) error {
	body, err := m.get(ctx, name)
	if err != nil {
		return err
	}
	defer body.Close()
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, body); err != nil {
		f.Close()
		return fmt.Errorf("download %s: %w", name, err)
	}
	return f.Close()
}

func (m *Manager) get(ctx context.Context, name string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.BaseURL+name, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gw2-updater")
	resp, err := m.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", name, err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("fetch %s: %s", name, resp.Status)
	}
	return resp.Body, nil
}

func fileMD5(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
