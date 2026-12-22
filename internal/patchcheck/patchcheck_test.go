package patchcheck

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	oldArc = "0123456789abcdef0123456789abcdef"
	newArc = "fedcba9876543210fedcba9876543210"
)

func date(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t, err = time.Parse("2006-01-02", s)
	}
	if err != nil {
		panic(err)
	}
	return t
}

func TestRuleA(t *testing.T) {
	saved := State{Build: 100, ArcMD5: oldArc}
	none := Dates{}
	cases := []struct {
		name  string
		saved State
		live  int
		arc   string
		want  bool
	}{
		{"first run", State{}, 101, oldArc, false},
		{"no patch", saved, 100, oldArc, false},
		{"patch with old arc", saved, 101, oldArc, true},
		{"patch with old arc, md5 in caps", saved, 101, strings.ToUpper(oldArc), true},
		{"patch with new arc", saved, 101, newArc, false},
		{"build lookup failed", saved, 0, oldArc, false},
		{"arc lookup failed", saved, 101, "", false},
		{"lower build (sources disagree)", saved, 99, oldArc, false},
	}
	for _, c := range cases {
		if got := ShouldWarn(c.saved, c.live, c.arc, none); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestRuleB(t *testing.T) {
	// Last start with ArcDPS on 10 Dec; since then ArcDPS was updated
	// (newArc), and the game was patched on 17 Dec.
	saved := State{Build: 100, ArcMD5: oldArc, LastStart: date("2026-12-10T20:00:00Z")}
	upd := date("2026-12-17")
	cases := []struct {
		name  string
		saved State
		live  int
		d     Dates
		want  bool
	}{
		{"arc before patch day", saved, 101, Dates{date("2026-12-15T23:02:24Z"), upd}, true},
		{"arc on patch day", saved, 101, Dates{date("2026-12-17T21:00:00Z"), upd}, false},
		{"arc after patch day", saved, 101, Dates{date("2026-12-18T02:00:00Z"), upd}, false},
		{"arc late evening UTC-8 is next day UTC", saved, 101, Dates{date("2026-12-16T23:30:00-08:00"), upd}, false},
		{"no patch", saved, 100, Dates{date("2026-12-15T00:00:00Z"), upd}, false},
		{"first run", State{}, 101, Dates{date("2026-12-15T00:00:00Z"), upd}, false},
		{"wiki late: newest update before last start", saved, 101, Dates{date("2026-12-05T00:00:00Z"), date("2026-12-08")}, false},
		{"update on the day of the last start counts", saved, 101, Dates{date("2026-12-09T00:00:00Z"), date("2026-12-10")}, true},
		{"wiki offline (no update date)", saved, 101, Dates{date("2026-12-15T00:00:00Z"), time.Time{}}, false},
		{"no Last-Modified", saved, 101, Dates{time.Time{}, upd}, false},
		{"no last-start time (v0.4.0 config)", State{Build: 100, ArcMD5: oldArc}, 101, Dates{date("2026-12-15T00:00:00Z"), upd}, true},
	}
	for _, c := range cases {
		if got := ShouldWarn(c.saved, c.live, newArc, c.d); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestNoThenNextStart(t *testing.T) {
	saved := State{Build: 100, ArcMD5: oldArc, LastStart: date("2026-12-10T20:00:00Z")}
	d := Dates{date("2026-12-15T23:02:24Z"), date("2026-12-17")}
	if !ShouldWarn(saved, 101, newArc, d) {
		t.Fatal("should warn")
	}
	// "No": start with ArcDPS anyway, which saves the new state.
	now := date("2026-12-18T09:00:00Z")
	saved = Next(saved, 101, newArc, now)
	if ShouldWarn(saved, 101, newArc, d) || ShouldWarn(saved, 101, oldArc, d) {
		t.Fatal("must not ask again for the same patch")
	}
	// A later patch on 19 Dec with the same ArcDPS warns again.
	if !ShouldWarn(saved, 102, newArc, Dates{d.ArcModified, date("2026-12-19")}) {
		t.Fatal("next patch should warn")
	}
}

func TestNext(t *testing.T) {
	now := date("2026-12-18T09:00:00+01:00")
	saved := State{Build: 100, ArcMD5: oldArc, LastStart: date("2026-12-10T00:00:00Z")}
	if got := Next(saved, 101, newArc, now); got.Build != 101 || got.ArcMD5 != newArc || !got.LastStart.Equal(now) || got.LastStart.Location() != time.UTC {
		t.Errorf("newer: %+v", got)
	}
	if got := Next(saved, 99, newArc, now); got.Build != 100 || got.ArcMD5 != newArc {
		t.Errorf("lower build must not replace higher: %+v", got)
	}
	if got := Next(saved, 0, newArc, now); got != saved {
		t.Errorf("unknown build: %+v", got)
	}
	if got := Next(saved, 101, "", now); got != saved {
		t.Errorf("unknown arc: %+v", got)
	}
	if got := Next(State{}, 5, strings.ToUpper(newArc), now); got.ArcMD5 != newArc {
		t.Errorf("first run: %+v", got)
	}
}

func serve(status int, body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
}

func TestLiveBuild(t *testing.T) {
	api := serve(200, `{"id": 211934}`)
	defer api.Close()
	cdn := serve(200, "211935 3855474 43203976 3855469 20660\n")
	defer cdn.Close()
	bad := serve(200, "<html>oops</html>")
	defer bad.Close()
	down := serve(503, "")
	defer down.Close()
	zero := serve(200, `{"id": 0}`)
	defer zero.Close()

	cases := []struct {
		name     string
		api, cdn string
		want     int
		wantErr  bool
	}{
		{"api answers", api.URL, cdn.URL, 211934, false},
		{"api down, cdn answers", down.URL, cdn.URL, 211935, false},
		{"api malformed, cdn answers", bad.URL, cdn.URL, 211935, false},
		{"api zero, cdn answers", zero.URL, cdn.URL, 211935, false},
		{"both down", down.URL, down.URL, 0, true},
		{"both malformed", bad.URL, bad.URL, 0, true},
		{"unreachable", "http://127.0.0.1:1/", "", 0, true},
	}
	for _, c := range cases {
		got, err := Source{API: c.api, CDN: c.cdn}.LiveBuild(context.Background())
		if (err != nil) != c.wantErr || got != c.want {
			t.Errorf("%s: got %d, %v", c.name, got, err)
		}
	}
}

// wiki serves allpages results per year prefix.
func wiki(pages map[int][]string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var year int
		fmt.Sscanf(r.URL.Query().Get("apprefix"), "Game updates/%d", &year)
		var items []string
		for _, p := range pages[year] {
			items = append(items, fmt.Sprintf(`{"pageid":1,"ns":0,"title":%q}`, "Game updates/"+p))
		}
		fmt.Fprintf(w, `{"batchcomplete":"","query":{"allpages":[%s]}}`, strings.Join(items, ","))
	}))
}

func TestLatestUpdate(t *testing.T) {
	now := date("2026-12-22T16:00:00Z")
	srv := wiki(map[int][]string{
		2026: {"2026-01-13", "2026-12-15", "2026-12-17", "2026 April Fools", "2026-12-30", "2026-02-30", "2026-12-17 (2)"},
		2025: {"2025-12-16"},
	})
	defer srv.Close()
	got, err := LatestUpdate(context.Background(), nil, srv.URL, now)
	if err != nil || !got.Equal(date("2026-12-17")) {
		t.Fatalf("got %v, %v (future and non-date titles must be ignored)", got, err)
	}

	// Year change: nothing in 2027 yet, so last year's newest counts.
	got, err = LatestUpdate(context.Background(), nil, srv.URL, date("2027-01-02T10:00:00Z"))
	if err != nil || !got.Equal(date("2026-12-30")) {
		t.Fatalf("year change: got %v, %v", got, err)
	}
	// Only a future date this year: falls back to last year.
	got, err = LatestUpdate(context.Background(), nil, srv.URL, date("2026-01-05T10:00:00Z"))
	if err != nil || !got.Equal(date("2025-12-16")) {
		t.Fatalf("future only: got %v, %v", got, err)
	}
}

func TestLatestUpdateFailures(t *testing.T) {
	now := date("2026-12-22T16:00:00Z")
	bad := serve(200, "<html>not json</html>")
	defer bad.Close()
	down := serve(503, "")
	defer down.Close()
	empty := wiki(nil)
	defer empty.Close()
	for name, u := range map[string]string{"malformed": bad.URL, "down": down.URL, "empty": empty.URL, "offline": "http://127.0.0.1:1/api.php"} {
		if got, err := LatestUpdate(context.Background(), nil, u, now); err == nil || !got.IsZero() {
			t.Errorf("%s: got %v, %v", name, got, err)
		}
	}
	// Slow wiki: the caller's short timeout wins.
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer slow.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := LatestUpdate(ctx, nil, slow.URL, now); err == nil {
		t.Error("slow: want timeout error")
	}
}
