package update

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNewerComparesNumberParts(t *testing.T) {
	if !Newer("0.1.4", "0.1.5") {
		t.Fatal("0.1.5 should be newer than 0.1.4")
	}
	if !Newer("0.1.4", "v0.1.10") {
		t.Fatal("0.1.10 should be newer than 0.1.4")
	}
	if Newer("0.1.4", "0.1.4") || Newer("0.1.5", "0.1.4") {
		t.Fatal("the same version and an older version are not updates")
	}
}

func TestParseReleaseKeepsTheTwoPrograms(t *testing.T) {
	body := []byte(`{
		"tag_name": "v0.1.5",
		"assets": [
			{"name": "receive-page.zip", "browser_download_url": "https://example.test/web.zip"},
			{"name": "ComPhone.exe", "browser_download_url": "https://example.test/ComPhone.exe"},
			{"name": "ComPhone.apk", "browser_download_url": "https://example.test/ComPhone.apk"}
		]
	}`)
	got, err := ParseRelease(body)
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != "0.1.5" || got.ExeURL != "https://example.test/ComPhone.exe" || got.ApkURL != "https://example.test/ComPhone.apk" {
		t.Fatalf("%#v", got)
	}
}

func TestParseReleaseRequiresBothPrograms(t *testing.T) {
	body := []byte(`{"tag_name":"v0.1.5","assets":[{"name":"ComPhone.exe","browser_download_url":"https://example.test/ComPhone.exe"}]}`)
	if _, err := ParseRelease(body); err == nil {
		t.Fatal("a release with only the Windows program should be refused")
	}
}

func TestFetchAndDownload(t *testing.T) {
	var gotUA string
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		if r.URL.Path == "/repos/DitsakornWa/14-comphone-forever/releases/latest" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"tag_name":"v0.2.0","assets":[
				{"name":"ComPhone.exe","browser_download_url":"` + srv.URL + `/ComPhone.exe"},
				{"name":"ComPhone.apk","browser_download_url":"` + srv.URL + `/ComPhone.apk"}
			]}`))
			return
		}
		_, _ = w.Write([]byte("file-" + filepath.Base(r.URL.Path)))
	}))
	defer srv.Close()

	rel, err := fetchLatest(context.Background(), srv.Client(), srv.URL, Repo)
	if err != nil {
		t.Fatal(err)
	}
	if gotUA != "ComPhone" {
		t.Fatalf("user agent %q", gotUA)
	}
	if !Newer("0.1.5", rel.Version) {
		t.Fatalf("expected an update, got %s", rel.Version)
	}
	dest := filepath.Join(t.TempDir(), "ComPhone.exe")
	if err := Download(context.Background(), srv.Client(), rel.ExeURL, dest); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "file-ComPhone.exe" {
		t.Fatalf("downloaded %q", b)
	}
}

func TestRepoFromPageReadsTheGitHubPage(t *testing.T) {
	got, err := RepoFromPage("https://github.com/DitsakornWa/14-comphone-forever/")
	if err != nil || got != "DitsakornWa/14-comphone-forever" {
		t.Fatalf("got %s %v", got, err)
	}
	if _, err := RepoFromPage("https://example.com/DitsakornWa/14-comphone-forever"); err == nil {
		t.Fatal("a page that is not GitHub should be refused")
	}
}

func TestMissingRelease(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer srv.Close()
	_, err := fetchLatest(context.Background(), srv.Client(), srv.URL, "x/y")
	if !errors.Is(err, ErrNoRelease) {
		t.Fatalf("got %v", err)
	}
}
