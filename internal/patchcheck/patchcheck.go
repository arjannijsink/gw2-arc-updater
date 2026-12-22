// Package patchcheck warns when Guild Wars 2 has been patched but ArcDPS
// has not been updated since. The launcher runs before the game patches
// itself, so it asks ArenaNet's servers for the live build instead of
// looking at the local game files.
package patchcheck

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

const (
	// APIURL is ArenaNet's documented build endpoint: {"id": 211934}.
	APIURL = "https://api.guildwars2.com/v2/build"
	// CDNURL is the patch server's manifest line; its first field is the build.
	CDNURL = "http://assetcdn.101.arenanetworks.com/latest64/101"
)

// State is what the launcher remembers from the last start with ArcDPS.
type State struct {
	Build  int
	ArcMD5 string
}

// Source asks the API first and falls back to the CDN.
type Source struct {
	Client *http.Client
	API    string
	CDN    string
}

// LiveBuild returns the current game build, or an error when neither
// source gives a usable number.
func (s Source) LiveBuild(ctx context.Context) (int, error) {
	b, apiErr := s.fromAPI(ctx)
	if apiErr == nil {
		return b, nil
	}
	b, cdnErr := s.fromCDN(ctx)
	if cdnErr == nil {
		return b, nil
	}
	return 0, fmt.Errorf("game build: api: %v; cdn: %v", apiErr, cdnErr)
}

func (s Source) fromAPI(ctx context.Context) (int, error) {
	body, err := s.get(ctx, s.API)
	if err != nil {
		return 0, err
	}
	var v struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal(body, &v); err != nil {
		return 0, fmt.Errorf("bad response: %w", err)
	}
	if v.ID <= 0 {
		return 0, fmt.Errorf("bad build id %d", v.ID)
	}
	return v.ID, nil
}

func (s Source) fromCDN(ctx context.Context) (int, error) {
	body, err := s.get(ctx, s.CDN)
	if err != nil {
		return 0, err
	}
	f := strings.Fields(string(body))
	if len(f) == 0 {
		return 0, fmt.Errorf("empty response")
	}
	n, err := strconv.Atoi(f[0])
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("bad build %q", f[0])
	}
	return n, nil
}

func (s Source) get(ctx context.Context, url string) ([]byte, error) {
	if url == "" {
		return nil, fmt.Errorf("no url")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gw2-updater")
	c := s.Client
	if c == nil {
		c = http.DefaultClient
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s", resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4096))
}

// ShouldWarn reports whether the game has been patched since the last start
// with ArcDPS (the live build is higher than the saved one) while the
// published ArcDPS is still the same build. live or arcMD5 being unknown
// (0 or "") never warns, and neither does a first run.
func ShouldWarn(saved State, live int, arcMD5 string) bool {
	if saved.Build <= 0 || saved.ArcMD5 == "" || live <= 0 || arcMD5 == "" {
		return false
	}
	return live > saved.Build && strings.EqualFold(arcMD5, saved.ArcMD5)
}

// Next is the state to save after a successful start with ArcDPS. A lower
// build never replaces a higher one, and unknown values keep the old state.
func Next(saved State, live int, arcMD5 string) State {
	if live <= 0 || arcMD5 == "" {
		return saved
	}
	if live < saved.Build {
		live = saved.Build
	}
	return State{Build: live, ArcMD5: strings.ToLower(arcMD5)}
}
