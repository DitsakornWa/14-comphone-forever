package netutil

import "testing"

func TestFormatJoinURL(t *testing.T) {
	got := FormatJoinURL("192.168.43.1", 8765, "8z88hv")
	want := "http://192.168.43.1:8765/8Z88HV"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	short := FormatJoinURL("192.168.43.1", 80, "k7m2")
	if short != "http://192.168.43.1/K7-M2" {
		t.Fatalf("got %q", short)
	}
	if TypeableJoin(short) != "192.168.43.1/K7-M2" {
		t.Fatal(TypeableJoin(short))
	}
	if TypeableJoin("https://word.trycloudflare.com/K7-M2") != "https://word.trycloudflare.com/K7-M2" {
		t.Fatal("https must keep its scheme")
	}
}

func TestIsJoinCode(t *testing.T) {
	if !IsJoinCode("8Z88HV") || !IsJoinCode("K7-M2") {
		t.Fatal("expected valid")
	}
	if IsJoinCode("localhost") {
		t.Fatal("expected invalid")
	}
}
