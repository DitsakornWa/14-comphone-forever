package qrscan

import (
	"testing"

	"github.com/skip2/go-qrcode"
)

func TestDecodeRoundTrip(t *testing.T) {
	const msg = "https://phone.trycloudflare.com/AB2CDE"
	png, err := qrcode.Encode(msg, qrcode.Medium, 256)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(png)
	if err != nil {
		t.Fatal(err)
	}
	if got != msg {
		t.Fatalf("got %q", got)
	}
}

func TestDecodeRejectsNonImage(t *testing.T) {
	if _, err := Decode([]byte("not an image")); err == nil {
		t.Fatal("expected an error")
	}
}
