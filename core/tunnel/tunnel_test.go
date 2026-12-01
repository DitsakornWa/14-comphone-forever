package tunnel

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	switch os.Getenv("COMPHONE_FAKE_CLOUDFLARED") {
	case "exit":
		fmt.Fprintln(os.Stderr, "2026-01-01T00:00:00Z INF Requesting new quick Tunnel on trycloudflare.com...")
		fmt.Fprintln(os.Stderr, "failed to parse quick Tunnel ID: invalid UUID length: 0")
		os.Exit(1)
	case "api":
		fmt.Fprintln(os.Stderr, `failed to request quick Tunnel: Post "https://api.trycloudflare.com/tunnel": context deadline exceeded`)
		os.Exit(1)
	case "url":
		fmt.Fprintln(os.Stderr, "2026-01-01T00:00:00Z INF |  https://word-word-word-word.trycloudflare.com  |")
		time.Sleep(20 * time.Second)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestPublishedURLSkipsAPIHost(t *testing.T) {
	line := `failed to request quick Tunnel: Post "https://api.trycloudflare.com/tunnel": timeout`
	if got := publishedURL(line); got != "" {
		t.Fatalf("api host parsed as tunnel URL %q", got)
	}
	got := publishedURL("visit https://word-word-word-word.trycloudflare.com now")
	if got != "https://word-word-word-word.trycloudflare.com" {
		t.Fatalf("got %q", got)
	}
}

func TestStartQuickReportsWhyCloudflaredExited(t *testing.T) {
	withFakeCloudflared(t, "exit")
	_, err := StartQuick(9)
	if err == nil || !strings.Contains(err.Error(), "invalid UUID length: 0") {
		t.Fatalf("error should include cloudflared's reason, got %v", err)
	}
	if strings.Contains(err.Error(), "https://") {
		t.Fatalf("failure was treated as a public URL: %v", err)
	}
}

func TestStartQuickDoesNotPublishAPIHost(t *testing.T) {
	withFakeCloudflared(t, "api")
	tun, err := StartQuick(9)
	if err == nil {
		defer tun.Stop()
		t.Fatalf("published %q from an API failure line", tun.PublicURL())
	}
	if !strings.Contains(err.Error(), "failed to request quick Tunnel") {
		t.Fatalf("got %v", err)
	}
}

func TestStartQuickReadsTryCloudflareURL(t *testing.T) {
	withFakeCloudflared(t, "url")
	tun, err := StartQuick(9)
	if err != nil {
		t.Fatal(err)
	}
	defer tun.Stop()
	if tun.PublicURL() != "https://word-word-word-word.trycloudflare.com" {
		t.Fatalf("got %q", tun.PublicURL())
	}
}

func withFakeCloudflared(t *testing.T, mode string) {
	t.Helper()
	orig := resolveCloudflared
	t.Cleanup(func() { resolveCloudflared = orig })
	resolveCloudflared = func() string { return os.Args[0] }
	t.Setenv("COMPHONE_FAKE_CLOUDFLARED", mode)
}
