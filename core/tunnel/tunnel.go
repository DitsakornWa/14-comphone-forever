package tunnel

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

var tryCloudflareURL = regexp.MustCompile(`https://[a-zA-Z0-9.-]+\.trycloudflare\.com`)

// resolveCloudflared is replaced by tests that spawn a fake cloudflared.
var resolveCloudflared = findCloudflared

// Tunnel wraps a cloudflared quick tunnel to expose a local port.
type Tunnel struct {
	mu     sync.Mutex
	cmd    *exec.Cmd
	cancel context.CancelFunc
	Public string
}

// Available reports whether cloudflared is on PATH or next to the exe.
func Available() bool {
	return findCloudflared() != ""
}

func findCloudflared() string {
	if p, err := exec.LookPath("cloudflared"); err == nil {
		return p
	}
	exe, err := os.Executable()
	if err == nil {
		cand := filepath.Join(filepath.Dir(exe), "cloudflared.exe")
		if runtime.GOOS != "windows" {
			cand = filepath.Join(filepath.Dir(exe), "cloudflared")
		}
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	return ""
}

// StartQuick opens a Cloudflare quick tunnel to http://127.0.0.1:port.
// A quick tunnel that dies before printing a hostname is tried again; the
// last cloudflared log line is included in the error.
func StartQuick(localPort int) (*Tunnel, error) {
	if resolveCloudflared() == "" {
		return nil, fmt.Errorf("cloudflared not found — install Cloudflare.cloudflared (winget) or place cloudflared next to ComPhone")
	}
	const attempts = 3
	var last error
	for attempt := 1; attempt <= attempts; attempt++ {
		t, err := startQuickOnce(localPort)
		if err == nil {
			return t, nil
		}
		last = err
		if attempt == attempts || !retryableQuickErr(err) {
			if attempt > 1 {
				return nil, fmt.Errorf("after %d attempts, %w", attempt, err)
			}
			return nil, err
		}
		time.Sleep(time.Duration(attempt) * time.Second)
	}
	return nil, last
}

func retryableQuickErr(err error) bool {
	return err != nil && strings.Contains(err.Error(), "exited before publishing a URL")
}

func startQuickOnce(localPort int) (*Tunnel, error) {
	bin := resolveCloudflared()
	if bin == "" {
		return nil, fmt.Errorf("cloudflared not found — install Cloudflare.cloudflared (winget) or place cloudflared next to ComPhone")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, bin, "tunnel", "--url", fmt.Sprintf("http://127.0.0.1:%d", localPort), "--no-autoupdate")
	configureChild(cmd)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, err
	}
	t := &Tunnel{cmd: cmd, cancel: cancel}

	urlCh := make(chan string, 1)
	done := make(chan struct{})
	var mu sync.Mutex
	var got []string
	var scanErr error
	go func() {
		defer close(done)
		sc := bufio.NewScanner(stderr)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		sent := false
		for sc.Scan() {
			line := sc.Text()
			if sent {
				continue
			}
			mu.Lock()
			got = append(got, line)
			mu.Unlock()
			if m := publishedURL(line); m != "" {
				sent = true
				urlCh <- m
			}
		}
		scanErr = sc.Err()
	}()

	timer := time.NewTimer(45 * time.Second)
	defer timer.Stop()
	select {
	case m := <-urlCh:
		t.mu.Lock()
		t.Public = m
		t.mu.Unlock()
		return t, nil
	case <-done:
		if m, ok := pendingURL(urlCh); ok {
			t.mu.Lock()
			t.Public = m
			t.mu.Unlock()
			return t, nil
		}
		_ = t.Stop()
		return nil, exitErr(snapshot(got, &mu), scanErr)
	case <-timer.C:
		_ = t.Stop()
		return nil, fmt.Errorf("timed out waiting for Cloudflare public URL%s", suffix(snapshot(got, &mu)))
	}
}

func pendingURL(urlCh <-chan string) (string, bool) {
	select {
	case m := <-urlCh:
		return m, m != ""
	default:
		return "", false
	}
}

func snapshot(lines []string, mu *sync.Mutex) []string {
	mu.Lock()
	defer mu.Unlock()
	out := make([]string, len(lines))
	copy(out, lines)
	return out
}

func exitErr(lines []string, scanErr error) error {
	msg := summarizeCloudflared(lines)
	if msg == "" && scanErr != nil {
		msg = scanErr.Error()
	}
	if msg == "" {
		return fmt.Errorf("cloudflared exited before publishing a URL")
	}
	if strings.Contains(msg, "invalid UUID length") || strings.Contains(msg, "failed to request quick Tunnel") || strings.Contains(msg, "provisioning failed") {
		return fmt.Errorf("cloudflared exited before publishing a URL: %s. Cloudflare did not return a tunnel address; try again", msg)
	}
	return fmt.Errorf("cloudflared exited before publishing a URL: %s", msg)
}

func suffix(lines []string) string {
	msg := summarizeCloudflared(lines)
	if msg == "" {
		return ""
	}
	return ": " + msg
}

func publishedURL(line string) string {
	for _, m := range tryCloudflareURL.FindAllString(line, -1) {
		host := strings.ToLower(strings.TrimPrefix(m, "https://"))
		host = strings.TrimRight(host, "/")
		if host == "" || host == "api.trycloudflare.com" {
			continue
		}
		return "https://" + host
	}
	return ""
}

func summarizeCloudflared(lines []string) string {
	var useful []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.Contains(line, " INF ") {
			continue
		}
		if strings.HasPrefix(line, "+-") || strings.HasPrefix(line, "|") {
			continue
		}
		useful = append(useful, line)
	}
	if len(useful) == 0 {
		return ""
	}
	if len(useful) > 4 {
		useful = useful[len(useful)-4:]
	}
	s := strings.Join(useful, "; ")
	if len(s) > 500 {
		s = s[len(s)-500:]
	}
	return s
}

func (t *Tunnel) Stop() error {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.cancel != nil {
		t.cancel()
		t.cancel = nil
	}
	if t.cmd != nil && t.cmd.Process != nil {
		_ = t.cmd.Process.Kill()
		_, _ = t.cmd.Process.Wait()
		t.cmd = nil
	}
	t.Public = ""
	return nil
}

func (t *Tunnel) PublicURL() string {
	if t == nil {
		return ""
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.Public
}
