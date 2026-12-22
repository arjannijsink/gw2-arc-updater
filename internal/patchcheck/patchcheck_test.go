package patchcheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const (
	oldArc = "0123456789abcdef0123456789abcdef"
	newArc = "fedcba9876543210fedcba9876543210"
)

func TestShouldWarn(t *testing.T) {
	saved := State{Build: 100, ArcMD5: oldArc}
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
		{"patch with old arc, md5 in caps", saved, 101, "0123456789ABCDEF0123456789ABCDEF", true},
		{"patch with new arc", saved, 101, newArc, false},
		{"build lookup failed", saved, 0, oldArc, false},
		{"arc lookup failed", saved, 101, "", false},
		{"lower build (sources disagree)", saved, 99, oldArc, false},
	}
	for _, c := range cases {
		if got := ShouldWarn(c.saved, c.live, c.arc); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestNext(t *testing.T) {
	saved := State{Build: 100, ArcMD5: oldArc}
	if got := Next(saved, 101, newArc); got != (State{101, newArc}) {
		t.Errorf("newer: %+v", got)
	}
	if got := Next(saved, 99, newArc); got.Build != 100 || got.ArcMD5 != newArc {
		t.Errorf("lower build must not replace higher: %+v", got)
	}
	if got := Next(saved, 0, newArc); got != saved {
		t.Errorf("unknown build: %+v", got)
	}
	if got := Next(saved, 101, ""); got != saved {
		t.Errorf("unknown arc: %+v", got)
	}
	if got := Next(State{}, 5, "ABCDEF0123456789ABCDEF0123456789"); got.ArcMD5 != "abcdef0123456789abcdef0123456789" {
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
