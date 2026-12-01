package server_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	cpcrypto "github.com/comphone/forever/core/crypto"
	"github.com/comphone/forever/core/server"
	"github.com/comphone/forever/core/session"
	"github.com/comphone/forever/core/version"
	"github.com/comphone/forever/web"
)

func startTestServer(t *testing.T, files []string, arts map[string]string) (*httptest.Server, *session.Session) {
	t.Helper()
	mgr := session.NewManager()
	sess, err := mgr.Start(files, 30*time.Minute, arts)
	if err != nil {
		t.Fatal(err)
	}
	api := &server.Server{Mgr: mgr, StaticFS: web.ReceiveFS(), Port: 0}
	ts := httptest.NewServer(api.Handler())
	t.Cleanup(ts.Close)
	t.Cleanup(mgr.Stop)
	return ts, sess
}

func writeTempFiles(t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b.pptx")
	if err := os.WriteFile(a, []byte("alpha-content"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("beta-deck"), 0o644); err != nil {
		t.Fatal(err)
	}
	return []string{a, b}
}

func TestTC03_JoinOK(t *testing.T) {
	ts, sess := startTestServer(t, writeTempFiles(t), nil)
	body := map[string]string{"code": sess.JoinCode}
	raw, _ := json.Marshal(body)
	res, err := http.Post(ts.URL+"/api/join", "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("status %d", res.StatusCode)
	}
	var out struct {
		Proof string `json:"proof"`
	}
	_ = json.NewDecoder(res.Body).Decode(&out)
	if out.Proof == "" || !cpcrypto.VerifyProof(sess.JoinCode, out.Proof) {
		t.Fatal("bad proof")
	}
}

func TestTC04_JoinBadCode(t *testing.T) {
	ts, _ := startTestServer(t, writeTempFiles(t), nil)
	raw, _ := json.Marshal(map[string]string{"code": "XXXXXX"})
	res, err := http.Post(ts.URL+"/api/join", "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("want 401 got %d", res.StatusCode)
	}
}

func TestTC05_TC06_FileListAuth(t *testing.T) {
	ts, sess := startTestServer(t, writeTempFiles(t), nil)
	proof, _ := cpcrypto.ProofToken(sess.JoinCode)

	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/files", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("TC-06 want 401 got %d", res.StatusCode)
	}

	req2, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/files", nil)
	req2.Header.Set("X-Join-Proof", proof)
	res2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 200 {
		t.Fatalf("TC-05 status %d", res2.StatusCode)
	}
	var out struct {
		Files []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"files"`
	}
	_ = json.NewDecoder(res2.Body).Decode(&out)
	if len(out.Files) != 2 {
		t.Fatalf("want 2 files got %d", len(out.Files))
	}
}

func TestTC07_DownloadPlainAndEnc(t *testing.T) {
	paths := writeTempFiles(t)
	ts, sess := startTestServer(t, paths, nil)
	proof, _ := cpcrypto.ProofToken(sess.JoinCode)
	key, _ := cpcrypto.DeriveKey(sess.JoinCode)

	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/files", nil)
	req.Header.Set("X-Join-Proof", proof)
	res, _ := http.DefaultClient.Do(req)
	var list struct {
		Files []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"files"`
	}
	_ = json.NewDecoder(res.Body).Decode(&list)
	res.Body.Close()

	var targetID string
	for _, f := range list.Files {
		if f.Name == "a.txt" {
			targetID = f.ID
		}
	}

	// Browser path: plaintext after proof
	reqPlain, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/files/"+targetID+"?plain=1", nil)
	reqPlain.Header.Set("X-Join-Proof", proof)
	resPlain, err := http.DefaultClient.Do(reqPlain)
	if err != nil {
		t.Fatal(err)
	}
	plainBody, _ := io.ReadAll(resPlain.Body)
	resPlain.Body.Close()
	if string(plainBody) != "alpha-content" {
		t.Fatalf("plain got %q", plainBody)
	}

	// Native path: encrypted
	req2, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/files/"+targetID, nil)
	req2.Header.Set("X-Join-Proof", proof)
	res2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	blob, _ := io.ReadAll(res2.Body)
	res2.Body.Close()
	plain, err := cpcrypto.Decrypt(key, blob)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != "alpha-content" {
		t.Fatalf("enc got %q", plain)
	}
}

func TestTC08_ZipPlainAndEnc(t *testing.T) {
	ts, sess := startTestServer(t, writeTempFiles(t), nil)
	proof, _ := cpcrypto.ProofToken(sess.JoinCode)
	key, _ := cpcrypto.DeriveKey(sess.JoinCode)

	reqPlain, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/zip?plain=1", nil)
	reqPlain.Header.Set("X-Join-Proof", proof)
	resPlain, err := http.DefaultClient.Do(reqPlain)
	if err != nil {
		t.Fatal(err)
	}
	zipBytes, _ := io.ReadAll(resPlain.Body)
	resPlain.Body.Close()
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
	}
	if !names["a.txt"] || !names["b.pptx"] {
		t.Fatalf("plain zip names %#v", names)
	}

	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/zip", nil)
	req.Header.Set("X-Join-Proof", proof)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	blob, _ := io.ReadAll(res.Body)
	res.Body.Close()
	plain, err := cpcrypto.Decrypt(key, blob)
	if err != nil {
		t.Fatal(err)
	}
	zr2, err := zip.NewReader(bytes.NewReader(plain), int64(len(plain)))
	if err != nil {
		t.Fatal(err)
	}
	names2 := map[string]bool{}
	for _, f := range zr2.File {
		names2[f.Name] = true
	}
	if !names2["a.txt"] || !names2["b.pptx"] {
		t.Fatalf("enc zip names %#v", names2)
	}
}

func TestTC09_ReceiveUI(t *testing.T) {
	ts, _ := startTestServer(t, writeTempFiles(t), nil)
	res, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 || !strings.Contains(string(body), "ComPhone") {
		t.Fatalf("UI missing ComPhone, status=%d", res.StatusCode)
	}
}

func TestTC10_InstallWindows(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "ComPhone.exe")
	if err := os.WriteFile(exe, []byte("fake-exe"), 0o644); err != nil {
		t.Fatal(err)
	}
	ts, _ := startTestServer(t, writeTempFiles(t), map[string]string{"windows": exe})
	res, err := http.Get(ts.URL + "/install/windows")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("status %d", res.StatusCode)
	}
	data, _ := io.ReadAll(res.Body)
	if string(data) != "fake-exe" {
		t.Fatalf("artifact mismatch")
	}
}

func TestSessionMetadataNoSecret(t *testing.T) {
	ts, sess := startTestServer(t, writeTempFiles(t), nil)
	res, err := http.Get(ts.URL + "/api/session")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if strings.Contains(string(raw), sess.JoinCode) {
		t.Fatal("session endpoint must not leak join code")
	}
}

func TestSessionReportsTheSharedVersion(t *testing.T) {
	ts, _ := startTestServer(t, writeTempFiles(t), nil)
	res, err := http.Get(ts.URL + "/api/session")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body struct {
		Host struct {
			VersionName string `json:"versionName"`
			VersionCode int    `json:"versionCode"`
		} `json:"host"`
		Install struct {
			AndroidVersionName string `json:"androidVersionName"`
			AndroidVersionCode int    `json:"androidVersionCode"`
			WindowsVersionName string `json:"windowsVersionName"`
		} `json:"install"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Host.VersionName != version.Name || body.Host.VersionCode != version.Code {
		t.Fatalf("host %s %d", body.Host.VersionName, body.Host.VersionCode)
	}
	if body.Install.AndroidVersionName != version.Name || body.Install.AndroidVersionCode != version.Code {
		t.Fatalf("android download %s %d", body.Install.AndroidVersionName, body.Install.AndroidVersionCode)
	}
	if body.Install.WindowsVersionName != version.Name {
		t.Fatalf("windows download %s", body.Install.WindowsVersionName)
	}
}

func TestJoinCodePathServesReceiveUI(t *testing.T) {
	ts, sess := startTestServer(t, writeTempFiles(t), nil)
	res, err := http.Get(ts.URL + "/" + sess.JoinCode)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("status %d", res.StatusCode)
	}
	raw, _ := io.ReadAll(res.Body)
	if !strings.Contains(string(raw), "ComPhone") {
		t.Fatal("expected receive page")
	}
}
