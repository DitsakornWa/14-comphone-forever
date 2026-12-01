package netutil

import "testing"

func TestFormatJoinURL(t *testing.T) {
	got := FormatJoinURL("192.168.43.1", 8765, "8z88hv")
	want := "http://192.168.43.1:8765/8Z88HV"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestIsJoinCode(t *testing.T) {
	if !IsJoinCode("8Z88HV") {
		t.Fatal("expected valid")
	}
	if IsJoinCode("localhost") {
		t.Fatal("expected invalid")
	}
}
