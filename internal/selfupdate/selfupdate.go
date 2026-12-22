// Package selfupdate checks GitHub for a newer release of the launcher and
// swaps the running exe for it, after checking its sha256.
package selfupdate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	// Repo is where releases are published.
	Repo = "arjannijsink/gw2-arc-updater"
	// AssetName is the exe attached to each release.
	AssetName = "gw2-updater.exe"
	// DefaultAPI is GitHub's REST API. No token is used or needed.
	DefaultAPI = "https://api.github.com"
)

// maxExeSize caps the download; the exe is about 10 MB.
const maxExeSize = 200 << 20

// ErrNotWritable means the launcher's folder can't be written to.
var ErrNotWritable = errors.New("folder is not writable")

// Release is the latest published release.
type Release struct {
	Version string // tag, e.g. v0.4.0
	URL     string // download URL of AssetName
	SHA256  string // lowercase hex, empty when the release has none
}

// Client talks to GitHub.
type Client struct {
	API  string
	HTTP *http.Client
}

func (c Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

// Latest returns the latest release. Any failure (no network, 404, no exe
// in the release) is an error; callers treat that as "no update".
func (c Client) Latest(ctx context.Context) (Release, error) {
	api := c.API
	if api == "" {
		api = DefaultAPI
	}
	body, err := c.get(ctx, api+"/repos/"+Repo+"/releases/latest", 1<<20)
	if err != nil {
		return Release{}, err
	}
	var r struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return Release{}, fmt.Errorf("release: %w", err)
	}
	rel := Release{Version: r.Tag}
	var sumURL string
	for _, a := range r.Assets {
		switch a.Name {
		case AssetName:
			rel.URL = a.URL
			if d, ok := strings.CutPrefix(a.Digest, "sha256:"); ok && validHex(d) {
				rel.SHA256 = strings.ToLower(d)
			}
		case AssetName + ".sha256":
			sumURL = a.URL
		}
	}
	if rel.URL == "" {
		return Release{}, fmt.Errorf("release %s has no %s", r.Tag, AssetName)
	}
	if rel.SHA256 == "" && sumURL != "" {
		if b, err := c.get(ctx, sumURL, 1024); err == nil {
			if f := strings.Fields(string(b)); len(f) > 0 && validHex(f[0]) {
				rel.SHA256 = strings.ToLower(f[0])
			}
		}
	}
	return rel, nil
}

func validHex(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func (c Client) get(ctx context.Context, u string, limit int64) ([]byte, error) {
	resp, err := c.open(ctx, u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}

// open GETs an https URL and refuses redirects to anything but https.
func (c Client) open(ctx context.Context, u string) (*http.Response, error) {
	if p, err := url.Parse(u); err != nil || p.Scheme != "https" {
		return nil, fmt.Errorf("refusing non-https url %q", u)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gw2-updater")
	req.Header.Set("Accept", "application/vnd.github+json, application/octet-stream")
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, err
	}
	if resp.Request.URL.Scheme != "https" {
		resp.Body.Close()
		return nil, fmt.Errorf("refusing redirect to %s", resp.Request.URL.Scheme)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("%s: %s", u, resp.Status)
	}
	return resp, nil
}

// Newer reports whether latest is a higher version than current. Both are
// vMAJOR.MINOR.PATCH; anything else (such as "dev") is never updated.
func Newer(current, latest string) bool {
	c, ok1 := parse(current)
	l, ok2 := parse(latest)
	if !ok1 || !ok2 {
		return false
	}
	for i := range c {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func parse(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// rename is os.Rename; tests swap it to make a step fail.
var rename = os.Rename

// OldPath is where the previous exe is kept until the next start.
func OldPath(exe string) string { return exe + ".old" }

// Install downloads rel next to exe, checks its sha256, and swaps it in:
// exe becomes exe.old and the new file takes exe's name (so a renamed
// launcher keeps its name). If the swap fails the old exe is put back.
// The caller then starts exe and quits.
func (c Client) Install(ctx context.Context, rel Release, exe string) error {
	if rel.SHA256 == "" {
		return fmt.Errorf("release %s has no checksum, so it was not installed", rel.Version)
	}
	dir := filepath.Dir(exe)
	tmp, err := os.CreateTemp(dir, ".gw2-updater-*.new")
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return fmt.Errorf("%w: %s. Move the launcher to a folder you can write to, or download the update from GitHub yourself", ErrNotWritable, dir)
		}
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	installed := false
	defer func() {
		if !installed {
			tmp.Close()
			os.Remove(tmpName)
		}
	}()

	resp, err := c.open(ctx, rel.URL)
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(tmp, h), io.LimitReader(resp.Body, maxExeSize))
	resp.Body.Close()
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("save download: %w", err)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != rel.SHA256 {
		return fmt.Errorf("checksum mismatch: got %s, release says %s. Nothing was changed", got, rel.SHA256)
	}
	if fi, err := os.Stat(exe); err == nil {
		os.Chmod(tmpName, fi.Mode().Perm())
	}

	old := OldPath(exe)
	if err := os.Remove(old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", filepath.Base(old), err)
	}
	if err := rename(exe, old); err != nil {
		return fmt.Errorf("move the current exe aside (is the folder writable?): %w", err)
	}
	if err := rename(tmpName, exe); err != nil {
		if rerr := rename(old, exe); rerr != nil {
			return fmt.Errorf("install update: %v; putting the old exe back also failed: %v (it is at %s)", err, rerr, old)
		}
		return fmt.Errorf("install update: %w. The old version was put back", err)
	}
	installed = true
	return nil
}

// Cleanup removes the exe.old left by a previous update.
func Cleanup(exe string) error {
	err := os.Remove(OldPath(exe))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
