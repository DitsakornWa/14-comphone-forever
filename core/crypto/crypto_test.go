package crypto

import "testing"

func TestRoundTrip(t *testing.T) {
	key, err := DeriveKey("7K4M2P")
	if err != nil {
		t.Fatal(err)
	}
	ct, err := Encrypt(key, []byte("hello comphone"))
	if err != nil {
		t.Fatal(err)
	}
	pt, err := Decrypt(key, ct)
	if err != nil {
		t.Fatal(err)
	}
	if string(pt) != "hello comphone" {
		t.Fatalf("got %q", pt)
	}
}

func TestProof(t *testing.T) {
	p, err := ProofToken("ABCDEF")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyProof("ABCDEF", p) {
		t.Fatal("proof should verify")
	}
	if VerifyProof("ABCDEF", "nope") {
		t.Fatal("bad proof should fail")
	}
}
