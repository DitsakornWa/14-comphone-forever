package netutil

import "testing"

func TestLooksPublicOrGuest(t *testing.T) {
	if !LooksPublicOrGuest("CafeGuest") {
		t.Fatal("expected guest-like")
	}
	if !LooksPublicOrGuest("Hotel_Free_WiFi") {
		t.Fatal("expected hotel free wifi")
	}
	if LooksPublicOrGuest("HomeNet") {
		t.Fatal("home should not warn")
	}
	if LooksPublicOrGuest("") {
		t.Fatal("empty should not warn")
	}
}

func TestPreferJoinIP(t *testing.T) {
	got := PreferJoinIP([]string{"10.0.0.5", "192.168.43.1"})
	if got != "192.168.43.1" {
		t.Fatalf("prefer hotspot subnet, got %s", got)
	}
	if PreferJoinIP(nil) == "" {
		t.Fatal("empty list should still return something")
	}
}

func TestParseSSIDIgnoresBSSID(t *testing.T) {
	sample := "    SSID                   : ChulaWiFi\r\n    AP BSSID               : 00:ea:bd:14:b6:4f\r\n"
	if got := ParseSSID(sample); got != "ChulaWiFi" {
		t.Fatalf("got %q", got)
	}
	if ParseSSID("    BSSID                  : aa:bb\r\n") != "" {
		t.Fatal("BSSID must not be treated as the network name")
	}
}

func TestLooksLockedCampus(t *testing.T) {
	if !LooksLockedCampus("ChulaWiFi") {
		t.Fatal("expected chula")
	}
	if !LooksLockedCampus("eduroam") {
		t.Fatal("expected eduroam")
	}
	if LooksLockedCampus("HomeNet") {
		t.Fatal("home is not campus")
	}
}
