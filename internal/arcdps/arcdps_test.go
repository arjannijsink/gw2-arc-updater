package arcdps

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func server(t *testing.T, dll []byte, hits *int) *httptest.Server {
	sum := md5.Sum(dll)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/d3d11.dll.md5sum":
			w.Write([]byte(hex.EncodeToString(sum[:]) + "  d3d11.dll\n"))
		case "/d3d11.dll":
			*hits++
			w.Write(dll)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func manager(t *testing.T, url string) *Manager {
	m := New(t.TempDir())
	m.BaseURL = url + "/"
	return m
}

func TestInstallUpdateAndUpToDate(t *testing.T) {
	hits := 0
	srv := server(t, []byte("v2"), &hits)
	m := manager(t, srv.URL)
	ctx := context.Background()

	if r, err := m.Update(ctx); err != nil || r != Installed {
		t.Fatalf("first update: %v, %v", r, err)
	}
	if r, err := m.Update(ctx); err != nil || r != UpToDate || hits != 1 {
		t.Fatalf("second update: %v, %v, hits=%d", r, err, hits)
	}

	os.WriteFile(filepath.Join(m.GameDir, dllName), []byte("v1"), 0o644)
	if r, err := m.Update(ctx); err != nil || r != Updated {
		t.Fatalf("update over old: %v, %v", r, err)
	}
	if b, _ := os.ReadFile(filepath.Join(m.GameDir, backupName)); string(b) != "v1" {
		t.Fatalf("backup = %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(m.GameDir, dllName)); string(b) != "v2" {
		t.Fatalf("dll = %q", b)
	}
}

func TestDisableEnable(t *testing.T) {
	hits := 0
	srv := server(t, []byte("v2"), &hits)
	m := manager(t, srv.URL)
	if _, err := m.Update(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := m.Disable(); err != nil || m.Enabled() {
		t.Fatalf("disable: %v, enabled=%v", err, m.Enabled())
	}
	if r, err := m.Update(context.Background()); err != nil || r != UpToDate || !m.Enabled() {
		t.Fatalf("re-enable via update: %v, %v, enabled=%v", r, err, m.Enabled())
	}
}

func TestChecksumMismatchKeepsOldDll(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/d3d11.dll.md5sum" {
			w.Write([]byte("00000000000000000000000000000000  d3d11.dll"))
			return
		}
		w.Write([]byte("corrupt"))
	}))
	defer srv.Close()
	m := manager(t, srv.URL)
	os.WriteFile(filepath.Join(m.GameDir, dllName), []byte("v1"), 0o644)
	if _, err := m.Update(context.Background()); err == nil {
		t.Fatal("expected checksum error")
	}
	if b, _ := os.ReadFile(filepath.Join(m.GameDir, dllName)); string(b) != "v1" {
		t.Fatalf("dll changed to %q", b)
	}
}

func TestRemoteModified(t *testing.T) {
	for name, c := range map[string]struct {
		header string
		ok     bool
	}{
		"present":   {"Sun, 15 Nov 2026 23:02:24 GMT", true},
		"missing":   {"", false},
		"malformed": {"last tuesday", false},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodHead {
				t.Errorf("%s: method %s", name, r.Method)
			}
			if c.header != "" {
				w.Header().Set("Last-Modified", c.header)
			}
		}))
		m := New(t.TempDir())
		m.BaseURL = srv.URL + "/"
		got, err := m.RemoteModified(context.Background())
		srv.Close()
		if (err == nil) != c.ok {
			t.Errorf("%s: err %v", name, err)
		}
		if c.ok && got.Format("2006-01-02T15:04:05Z07:00") != "2026-11-15T23:02:24Z" {
			t.Errorf("%s: got %v", name, got)
		}
	}
}
