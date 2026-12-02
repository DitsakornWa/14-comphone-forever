package session

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const DefaultTTL = 30 * time.Minute

// FileMeta describes a file offered by the sender.
type FileMeta struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Path     string `json:"-"`
}

// Session is an in-memory transfer session hosted by the sender.
type Session struct {
	mu        sync.RWMutex
	ID        string
	JoinCode  string
	CreatedAt time.Time
	ExpiresAt time.Time
	Files     []FileMeta
	Artifacts map[string]string // "windows"|"android" -> path
}

// Manager holds the active session (one at a time for v1).
type Manager struct {
	mu   sync.RWMutex
	cur  *Session
}

func NewManager() *Manager {
	return &Manager{}
}

func randomCode(n int) (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	out := make([]byte, n)
	for i := range b {
		out[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(out), nil
}

func randomID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Start creates a new session with the given file paths.
func (m *Manager) Start(paths []string, ttl time.Duration, artifacts map[string]string) (*Session, error) {
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	code, err := randomCode(4)
	if err != nil {
		return nil, err
	}
	id, err := randomID()
	if err != nil {
		return nil, err
	}
	files := make([]FileMeta, 0, len(paths))
	for _, p := range paths {
		fi, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", p, err)
		}
		if fi.IsDir() {
			return nil, fmt.Errorf("directories not supported in v1: %s", p)
		}
		fid, err := randomID()
		if err != nil {
			return nil, err
		}
		files = append(files, FileMeta{
			ID:   fid,
			Name: filepath.Base(p),
			Size: fi.Size(),
			Path: p,
		})
	}
	arts := map[string]string{}
	for k, v := range artifacts {
		if v == "" {
			continue
		}
		fi, err := os.Stat(v)
		if err != nil || fi.IsDir() {
			continue
		}
		if strings.EqualFold(k, "windows") && fi.Size() < 500_000 {
			continue
		}
		arts[strings.ToLower(k)] = v
	}
	s := &Session{
		ID:        id,
		JoinCode:  code,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(ttl),
		Files:     files,
		Artifacts: arts,
	}
	m.mu.Lock()
	m.cur = s
	m.mu.Unlock()
	return s, nil
}

func (m *Manager) Current() *Session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.cur == nil {
		return nil
	}
	if time.Now().After(m.cur.ExpiresAt) {
		return nil
	}
	return m.cur
}

func (m *Manager) Stop() {
	m.mu.Lock()
	m.cur = nil
	m.mu.Unlock()
}

func (s *Session) FileByID(id string) *FileMeta {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i := range s.Files {
		if s.Files[i].ID == id {
			return &s.Files[i]
		}
	}
	return nil
}

func (s *Session) HasArtifact(kind string) bool {
	_, ok := s.Artifacts[strings.ToLower(kind)]
	return ok
}

func (s *Session) ArtifactPath(kind string) string {
	return s.Artifacts[strings.ToLower(kind)]
}

func (s *Session) Expired() bool {
	return time.Now().After(s.ExpiresAt)
}
