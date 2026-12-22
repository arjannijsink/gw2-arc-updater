package selfupdate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var newExe = []byte("new launcher build")

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// fakeGitHub serves a latest release with the given digest and optional
// .sha256 asset, and the exe itself.
func fakeGitHub(t *testing.T, status int, tag, digest, sumFile string) (*httptest.Server, Client) {
	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/" + Repo + "/releases/latest":
			if status != 200 {
				w.WriteHeader(status)
				return
			}
			assets := fmt.Sprintf(`{"name":%q,"browser_download_url":%q,"digest":%q}`, AssetName, srv.URL+"/dl/exe", digest)
			if sumFile != "" {
				assets += fmt.Sprintf(`,{"name":%q,"browser_download_url":%q}`, AssetName+".sha256", srv.URL+"/dl/sum")
			}
			fmt.Fprintf(w, `{"tag_name":%q,"assets":[%s]}`, tag, assets)
		case "/dl/exe":
			w.Write(newExe)
		case "/dl/sum":
			w.Write([]byte(sumFile))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, Client{API: srv.URL, HTTP: srv.Client()}
}

func TestNewer(t *testing.T) {
	cases := []struct {
		cur, latest string
		want        bool
	}{
		{"v0.3.0", "v0.4.0", true},
		{"v0.3.0", "v0.3.0", false},
		{"v0.4.0", "v0.3.0", false},
		{"v0.9.0", "v0.10.0", true},
		{"v1.0.0", "v0.99.99", false},
		{"v0.3.9", "v0.3.10", true},
		{"dev", "v9.9.9", false},
		{"v0.3.0", "nightly", false},
		{"v0.3", "v0.4.0", false},
	}
	for _, c := range cases {
		if got := Newer(c.cur, c.latest); got != c.want {
			t.Errorf("Newer(%q, %q) = %v", c.cur, c.latest, got)
		}
	}
}

func TestLatestDigest(t *testing.T) {
	_, c := fakeGitHub(t, 200, "v0.4.0", "sha256:"+strings.ToUpper(sum(newExe)), "")
	rel, err := c.Latest(context.Background())
	if err != nil || rel.Version != "v0.4.0" || rel.SHA256 != sum(newExe) {
		t.Fatalf("%+v %v", rel, err)
	}
}

func TestLatestSumFile(t *testing.T) {
	_, c := fakeGitHub(t, 200, "v0.4.0", "", sum(newExe)+"  gw2-updater.exe\n")
	rel, err := c.Latest(context.Background())
	if err != nil || rel.SHA256 != sum(newExe) {
		t.Fatalf("%+v %v", rel, err)
	}
}

func TestLatest404(t *testing.T) {
	_, c := fakeGitHub(t, 404, "", "", "")
	if _, err := c.Latest(context.Background()); err == nil {
		t.Fatal("want error on 404")
	}
}

func TestLatestRefusesHTTP(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	if _, err := (Client{API: srv.URL}).Latest(context.Background()); err == nil || !strings.Contains(err.Error(), "non-https") {
		t.Fatalf("want non-https error, got %v", err)
	}
}

func setupExe(t *testing.T, name string) string {
	dir := t.TempDir()
	exe := filepath.Join(dir, name)
	if err := os.WriteFile(exe, []byte("old launcher"), 0o755); err != nil {
		t.Fatal(err)
	}
	return exe
}

func read(t *testing.T, p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func leftovers(t *testing.T, dir string) []string {
	m, _ := filepath.Glob(filepath.Join(dir, ".gw2-updater-*.new"))
	return m
}

func TestInstall(t *testing.T) {
	srv, c := fakeGitHub(t, 200, "v0.4.0", "sha256:"+sum(newExe), "")
	exe := setupExe(t, "my-launcher.exe") // renamed by the user
	rel := Release{Version: "v0.4.0", URL: srv.URL + "/dl/exe", SHA256: sum(newExe)}
	if err := c.Install(context.Background(), rel, exe); err != nil {
		t.Fatal(err)
	}
	if read(t, exe) != string(newExe) || read(t, OldPath(exe)) != "old launcher" {
		t.Fatal("swap did not happen")
	}
	if l := leftovers(t, filepath.Dir(exe)); len(l) > 0 {
		t.Fatalf("temp files left: %v", l)
	}
	// next start removes the .old file
	if err := Cleanup(exe); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(OldPath(exe)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(".old still there")
	}
	if err := Cleanup(exe); err != nil {
		t.Fatalf("cleanup without .old: %v", err)
	}
}

func TestInstallChecksumMismatch(t *testing.T) {
	srv, c := fakeGitHub(t, 200, "v0.4.0", "", "")
	exe := setupExe(t, AssetName)
	rel := Release{Version: "v0.4.0", URL: srv.URL + "/dl/exe", SHA256: sum([]byte("something else"))}
	err := c.Install(context.Background(), rel, exe)
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("got %v", err)
	}
	if read(t, exe) != "old launcher" || len(leftovers(t, filepath.Dir(exe))) > 0 {
		t.Fatal("exe changed or temp left after mismatch")
	}
}

func TestInstallMissingChecksum(t *testing.T) {
	srv, c := fakeGitHub(t, 200, "v0.4.0", "", "")
	rel, err := c.Latest(context.Background())
	if err != nil || rel.SHA256 != "" {
		t.Fatalf("%+v %v", rel, err)
	}
	exe := setupExe(t, AssetName)
	rel.URL = srv.URL + "/dl/exe"
	if err := c.Install(context.Background(), rel, exe); err == nil || !strings.Contains(err.Error(), "no checksum") {
		t.Fatalf("got %v", err)
	}
	if read(t, exe) != "old launcher" {
		t.Fatal("exe changed")
	}
}

func TestInstallFailedSwapRestores(t *testing.T) {
	srv, c := fakeGitHub(t, 200, "v0.4.0", "", "")
	exe := setupExe(t, AssetName)
	calls := 0
	rename = func(a, b string) error {
		calls++
		if calls == 2 { // moving the new exe into place
			return errors.New("disk on fire")
		}
		return os.Rename(a, b)
	}
	defer func() { rename = os.Rename }()
	rel := Release{Version: "v0.4.0", URL: srv.URL + "/dl/exe", SHA256: sum(newExe)}
	err := c.Install(context.Background(), rel, exe)
	if err == nil || !strings.Contains(err.Error(), "put back") {
		t.Fatalf("got %v", err)
	}
	if read(t, exe) != "old launcher" {
		t.Fatal("old exe not restored")
	}
	if _, err := os.Stat(OldPath(exe)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(".old should be gone after restore")
	}
	if len(leftovers(t, filepath.Dir(exe))) > 0 {
		t.Fatal("temp file left")
	}
}

func TestInstallNotWritable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write anywhere")
	}
	srv, c := fakeGitHub(t, 200, "v0.4.0", "", "")
	exe := setupExe(t, AssetName)
	dir := filepath.Dir(exe)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755)
	if f, err := os.CreateTemp(dir, "probe"); err == nil {
		f.Close()
		os.Remove(f.Name())
		t.Skip("read-only folders are not enforced here (Windows)")
	}
	rel := Release{Version: "v0.4.0", URL: srv.URL + "/dl/exe", SHA256: sum(newExe)}
	if err := c.Install(context.Background(), rel, exe); !errors.Is(err, ErrNotWritable) {
		t.Fatalf("got %v", err)
	}
}
