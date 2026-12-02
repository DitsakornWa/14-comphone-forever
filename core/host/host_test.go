package host_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/comphone/forever/core/host"
)

func TestC9_WarnPublicFromSSIDHint(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "x.txt")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := host.New()
	t.Cleanup(func() { _ = h.Stop() })

	okNet, err := h.Start([]string{f}, nil, "HomeNet", 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if okNet.WarnPublic {
		t.Fatal("HomeNet should not warn")
	}
	_ = h.Stop()

	guest, err := h.Start([]string{f}, nil, "CafeGuest", 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if !guest.WarnPublic {
		t.Fatal("CafeGuest should warn (C9 data path)")
	}
	if guest.JoinCode == "" || guest.PrimaryURL == "" {
		t.Fatal("missing join URL/code")
	}
	if guest.PrimaryURL != "" && guest.JoinCode != "" {
		// URL must carry code for QR / PC paste (C10 bootstrap payload)
		dashed := guest.JoinCode[:2] + "-" + guest.JoinCode[2:]
		if !contains(guest.PrimaryURL, dashed) {
			t.Fatalf("primary URL missing code: %s", guest.PrimaryURL)
		}
	}
}

func TestLockedCampusQRIsNotALocalAddress(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "x.txt")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	host.SetJoinHooks(
		func() bool { return true },
		func(port int) (string, func() error, error) {
			return "https://phone.trycloudflare.com", func() error { return nil }, nil
		},
		func() string { return "ChulaWiFi" },
	)
	t.Cleanup(host.ResetJoinHooks)

	h := host.New()
	t.Cleanup(func() { _ = h.Stop() })

	res, err := h.Start([]string{f}, nil, "", 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(res.PrimaryURL, "https://phone.trycloudflare.com/") || !strings.Contains(res.PrimaryURL, res.JoinCode[:2]+"-"+res.JoinCode[2:]) {
		t.Fatalf("phone on locked Wi-Fi cannot open QR %s", res.PrimaryURL)
	}
	if strings.Contains(res.PrimaryURL, "comphone.local") {
		t.Fatalf("QR still uses a local name: %s", res.PrimaryURL)
	}

	_ = h.Stop()
	host.SetJoinHooks(func() bool { return false }, nil, func() string { return "ChulaWiFi" })
	if _, err := h.Start([]string{f}, nil, "ChulaWiFi", 0, true); err == nil || !strings.Contains(strings.ToLower(err.Error()), "internet link") {
		t.Fatalf("expected a local-QR refusal, got %v", err)
	}
}

func TestEmptyNameUsesInternetLink(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "x.txt")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	host.SetJoinHooks(
		func() bool { return true },
		func(port int) (string, func() error, error) {
			return "https://phone.trycloudflare.com", func() error { return nil }, nil
		},
		func() string { return "" },
	)
	t.Cleanup(host.ResetJoinHooks)

	h := host.New()
	t.Cleanup(func() { _ = h.Stop() })

	res, err := h.Start([]string{f}, nil, "", 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(res.PrimaryURL, "https://phone.trycloudflare.com/") {
		t.Fatalf("empty Wi-Fi name should still use Internet link, got %s", res.PrimaryURL)
	}
	localListed := false
	for _, u := range res.URLs {
		if strings.HasPrefix(u, "http://") {
			localListed = true
		}
	}
	if !localListed {
		t.Fatal("local addresses should remain listed beside the Internet-link QR")
	}
}

func TestClearedBoxStaysLocalOnCampus(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "x.txt")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	host.SetJoinHooks(
		func() bool { return true },
		func(port int) (string, func() error, error) {
			t.Fatal("a cleared Internet-link box must not open a tunnel")
			return "", nil, nil
		},
		func() string { return "ChulaWiFi" },
	)
	t.Cleanup(host.ResetJoinHooks)

	h := host.New()
	t.Cleanup(func() { _ = h.Stop() })

	res, err := h.Start([]string{f}, nil, "", 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(res.PrimaryURL, "http://") || strings.Contains(res.PrimaryURL, "trycloudflare.com") {
		t.Fatalf("cleared box on a campus name should stay local, got %s", res.PrimaryURL)
	}
}

func TestHomeQRUsesLanAddress(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "x.txt")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := host.New()
	t.Cleanup(func() { _ = h.Stop() })

	res, err := h.Start([]string{f}, nil, "HomeNet", 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(res.PrimaryURL, "http://") || strings.Contains(res.PrimaryURL, "comphone.local") {
		t.Fatalf("home QR should be a local IP link, got %s", res.PrimaryURL)
	}
	if len(res.JoinCode) != 4 || !strings.Contains(res.PrimaryURL, res.JoinCode[:2]+"-"+res.JoinCode[2:]) {
		t.Fatalf("primary URL missing code: %s", res.PrimaryURL)
	}
	if res.TypeableURL != strings.TrimPrefix(res.PrimaryURL, "http://") {
		t.Fatalf("typeable address %s", res.TypeableURL)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		(func() bool {
			for i := 0; i+len(sub) <= len(s); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
			return false
		})())
}
