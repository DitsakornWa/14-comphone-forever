package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	cpcrypto "github.com/comphone/forever/core/crypto"
	"github.com/comphone/forever/core/netutil"
	"github.com/comphone/forever/core/session"
	"github.com/comphone/forever/core/version"
)

// Server hosts the receive UI and encrypted file API.
type Server struct {
	Mgr       *session.Manager
	StaticFS  http.FileSystem // receive web assets; may be nil
	Port      int
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/session", s.handleSession)
	mux.HandleFunc("/api/join", s.handleJoin)
	mux.HandleFunc("/api/files", s.handleFiles)
	mux.HandleFunc("/api/files/", s.handleFileDownload)
	mux.HandleFunc("/api/zip", s.handleZip)
	mux.HandleFunc("/install/", s.handleInstall)
	if s.StaticFS != nil {
		mux.HandleFunc("/", s.handleRoot)
	} else {
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "receive UI not embedded", http.StatusNotFound)
		})
	}
	return withCORS(mux)
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	seg := strings.Trim(strings.TrimPrefix(r.URL.Path, "/"), "/")
	if seg == "" || netutil.IsJoinCode(seg) {
		s.serveReceiveUI(w, r)
		return
	}
	http.FileServer(s.StaticFS).ServeHTTP(w, r)
}

func (s *Server) serveReceiveUI(w http.ResponseWriter, r *http.Request) {
	if s.StaticFS == nil {
		http.Error(w, "receive UI not embedded", http.StatusNotFound)
		return
	}
	f, err := s.StaticFS.Open("index.html")
	if err != nil {
		http.Error(w, "receive UI missing", http.StatusNotFound)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		http.Error(w, "receive UI read", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Join-Proof")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireSession() (*session.Session, error) {
	cur := s.Mgr.Current()
	if cur == nil || cur.Expired() {
		return nil, fmt.Errorf("no active session")
	}
	return cur, nil
}

func (s *Server) requireProof(r *http.Request, sess *session.Session) bool {
	proof := r.Header.Get("X-Join-Proof")
	if proof == "" {
		proof = r.URL.Query().Get("proof")
	}
	return cpcrypto.VerifyProof(sess.JoinCode, proof)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	sess, err := s.requireSession()
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":        sess.ID,
		"expiresAt": sess.ExpiresAt.UTC().Format(time.RFC3339),
		"fileCount": len(sess.Files),
		"host": map[string]any{
			"versionName": version.Name,
			"versionCode": version.Code,
		},
		"install": map[string]any{
			"windows":              sess.HasArtifact("windows"),
			"android":              sess.HasArtifact("android"),
			"androidVersionName":   version.Name,
			"androidVersionCode":   version.Code,
			"windowsVersionName":   version.Name,
		},
	})
}

func (s *Server) handleJoin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	sess, err := s.requireSession()
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
		return
	}
	code := strings.ToUpper(strings.TrimSpace(body.Code))
	code = strings.ReplaceAll(code, "-", "")
	if code != sess.JoinCode {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid code"})
		return
	}
	proof, err := cpcrypto.ProofToken(sess.JoinCode)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "proof"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"proof": proof,
		"id":    sess.ID,
	})
}

func (s *Server) handleFiles(w http.ResponseWriter, r *http.Request) {
	sess, err := s.requireSession()
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	if !s.requireProof(r, sess) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	type item struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Size int64  `json:"size"`
	}
	list := make([]item, 0, len(sess.Files))
	for _, f := range sess.Files {
		list = append(list, item{ID: f.ID, Name: f.Name, Size: f.Size})
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": list})
}

func (s *Server) handleFileDownload(w http.ResponseWriter, r *http.Request) {
	sess, err := s.requireSession()
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if !s.requireProof(r, sess) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/files/")
	id = path.Base(id)
	meta := sess.FileByID(id)
	if meta == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	plain, err := os.ReadFile(meta.Path)
	if err != nil {
		http.Error(w, "read failed", http.StatusInternalServerError)
		return
	}
	// Browser on http:// (not HTTPS) cannot use WebCrypto subtle — serve plaintext after proof.
	if r.URL.Query().Get("plain") == "1" {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Filename", meta.Name)
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", meta.Name))
		_, _ = w.Write(plain)
		return
	}
	key, err := cpcrypto.DeriveKey(sess.JoinCode)
	if err != nil {
		http.Error(w, "key", http.StatusInternalServerError)
		return
	}
	blob, err := cpcrypto.Encrypt(key, plain)
	if err != nil {
		http.Error(w, "encrypt", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Filename", meta.Name)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.enc\"", meta.Name))
	_, _ = w.Write(blob)
}

func (s *Server) handleZip(w http.ResponseWriter, r *http.Request) {
	sess, err := s.requireSession()
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if !s.requireProof(r, sess) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range sess.Files {
		data, err := os.ReadFile(f.Path)
		if err != nil {
			http.Error(w, "read failed", http.StatusInternalServerError)
			return
		}
		fw, err := zw.Create(f.Name)
		if err != nil {
			http.Error(w, "zip", http.StatusInternalServerError)
			return
		}
		if _, err := fw.Write(data); err != nil {
			http.Error(w, "zip write", http.StatusInternalServerError)
			return
		}
	}
	if err := zw.Close(); err != nil {
		http.Error(w, "zip close", http.StatusInternalServerError)
		return
	}
	if r.URL.Query().Get("plain") == "1" {
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", "attachment; filename=\"comphone-files.zip\"")
		_, _ = w.Write(buf.Bytes())
		return
	}
	key, err := cpcrypto.DeriveKey(sess.JoinCode)
	if err != nil {
		http.Error(w, "key", http.StatusInternalServerError)
		return
	}
	blob, err := cpcrypto.Encrypt(key, buf.Bytes())
	if err != nil {
		http.Error(w, "encrypt", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename=\"comphone-files.zip.enc\"")
	_, _ = w.Write(blob)
}

func (s *Server) handleInstall(w http.ResponseWriter, r *http.Request) {
	sess, err := s.requireSession()
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	kind := strings.TrimPrefix(r.URL.Path, "/install/")
	kind = strings.ToLower(path.Base(kind))
	p := sess.ArtifactPath(kind)
	if p == "" {
		http.Error(w, "artifact not available", http.StatusNotFound)
		return
	}
	f, err := os.Open(p)
	if err != nil {
		http.Error(w, "open", http.StatusInternalServerError)
		return
	}
	defer f.Close()
	name := path.Base(p)
	mime := "application/octet-stream"
	if strings.HasSuffix(strings.ToLower(name), ".apk") {
		mime = "application/vnd.android.package-archive"
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", name))
	_, _ = io.Copy(w, f)
}

// ListenAndServe starts HTTP on the given address (e.g. ":8765").
func (s *Server) ListenAndServe(addr string) error {
	return http.ListenAndServe(addr, s.Handler())
}
