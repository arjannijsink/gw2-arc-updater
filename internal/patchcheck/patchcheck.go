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
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// APIURL is ArenaNet's documented build endpoint: {"id": 211934}.
	APIURL = "https://api.guildwars2.com/v2/build"
	// CDNURL is the patch server's manifest line; its first field is the build.
	CDNURL = "http://assetcdn.101.arenanetworks.com/latest64/101"
)

// State is what the launcher remembers from the last start with ArcDPS.
type State struct {
	Build     int
	ArcMD5    string
	LastStart time.Time // zero when unknown (configs from v0.4.0)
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
	return io.ReadAll(io.LimitReader(resp.Body, 256<<10))
}

// ShouldWarn reports whether ArcDPS hasn't been updated since a game patch:
// rule (a) SameArc or rule (b) ArcOlderThanUpdate. Unknown values (0, "",
// zero times) never warn, and neither does a first run.
func ShouldWarn(saved State, live int, arcMD5 string, d Dates) bool {
	return SameArc(saved, live, arcMD5) || ArcOlderThanUpdate(saved, live, d)
}

// Next is the state to save after a successful start with ArcDPS at time
// now. A lower build never replaces a higher one, and unknown values keep
// the old state.
func Next(saved State, live int, arcMD5 string, now time.Time) State {
	if live <= 0 || arcMD5 == "" {
		return saved
	}
	if live < saved.Build {
		live = saved.Build
	}
	return State{Build: live, ArcMD5: strings.ToLower(arcMD5), LastStart: now.UTC()}
}

// WikiAPI is the Guild Wars 2 wiki's MediaWiki API. Each game update has a
// page titled "Game updates/YYYY-MM-DD".
const WikiAPI = "https://wiki.guildwars2.com/api.php"

// Dates are the extra facts for spotting a patch that came after an ArcDPS
// update. A zero time means unknown.
type Dates struct {
	ArcModified time.Time // Last-Modified of the published d3d11.dll
	Update      time.Time // day of the newest game update (UTC midnight)
}

// Patched reports whether the live build is higher than the saved one.
// A first run (nothing saved) is never "patched".
func Patched(saved State, live int) bool {
	return saved.Build > 0 && saved.ArcMD5 != "" && live > saved.Build
}

// SameArc is rule (a): patched, and ArcDPS is still the one from the last
// start with ArcDPS.
func SameArc(saved State, live int, arcMD5 string) bool {
	return Patched(saved, live) && arcMD5 != "" && strings.EqualFold(arcMD5, saved.ArcMD5)
}

// ArcOlderThanUpdate is rule (b): patched, the newest game update is on or
// after the day of the last start with ArcDPS, and the published ArcDPS is
// from an earlier day than that update. Without both dates it says no; the
// wiki has no times, so ArcDPS from the update day itself doesn't count.
func ArcOlderThanUpdate(saved State, live int, d Dates) bool {
	if !Patched(saved, live) || d.ArcModified.IsZero() || d.Update.IsZero() {
		return false
	}
	update := day(d.Update)
	if !saved.LastStart.IsZero() && update.Before(day(saved.LastStart)) {
		return false
	}
	return day(d.ArcModified).Before(update)
}

func day(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// LatestUpdate returns the day of the newest game update listed on the wiki,
// up to today. It looks at this year, and at last year when this year has
// none yet.
func LatestUpdate(ctx context.Context, c *http.Client, api string, now time.Time) (time.Time, error) {
	today := day(now)
	for _, y := range []int{today.Year(), today.Year() - 1} {
		latest, err := latestInYear(ctx, c, api, y, today)
		if err != nil {
			return time.Time{}, err
		}
		if !latest.IsZero() {
			return latest, nil
		}
	}
	return time.Time{}, fmt.Errorf("no game updates found on the wiki")
}

func latestInYear(ctx context.Context, c *http.Client, api string, year int, today time.Time) (time.Time, error) {
	q := url.Values{
		"action":   {"query"},
		"list":     {"allpages"},
		"apprefix": {fmt.Sprintf("Game updates/%d", year)},
		"aplimit":  {"500"},
		"format":   {"json"},
	}
	body, err := Source{Client: c}.get(ctx, api+"?"+q.Encode())
	if err != nil {
		return time.Time{}, err
	}
	var r struct {
		Query struct {
			AllPages []struct {
				Title string `json:"title"`
			} `json:"allpages"`
		} `json:"query"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return time.Time{}, fmt.Errorf("wiki: %w", err)
	}
	var latest time.Time
	for _, p := range r.Query.AllPages {
		s, ok := strings.CutPrefix(p.Title, "Game updates/")
		if !ok || len(s) != len("2006-01-02") {
			continue
		}
		t, err := time.Parse("2006-01-02", s)
		if err != nil || t.After(today) {
			continue
		}
		if t.After(latest) {
			latest = t
		}
	}
	return latest, nil
}
