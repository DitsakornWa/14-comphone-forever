package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"

	"golang.org/x/crypto/hkdf"
)

const (
	KeySize   = 32
	NonceSize = 12
)

// DeriveKey turns a join code into a 32-byte AES key.
func DeriveKey(joinCode string) ([]byte, error) {
	hkdfReader := hkdf.New(sha256.New, []byte(joinCode), []byte("comphone-v1"), []byte("session-key"))
	key := make([]byte, KeySize)
	if _, err := io.ReadFull(hkdfReader, key); err != nil {
		return nil, fmt.Errorf("derive key: %w", err)
	}
	return key, nil
}

// Encrypt encrypts plaintext with AES-GCM. Output is nonce||ciphertext.
func Encrypt(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, NonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// Decrypt decrypts nonce||ciphertext produced by Encrypt.
func Decrypt(key, blob []byte) ([]byte, error) {
	if len(blob) < NonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce, ct := blob[:NonceSize], blob[NonceSize:]
	return gcm.Open(nil, nonce, ct, nil)
}

// ProofToken is a base64 authenticator proving knowledge of the join code.
func ProofToken(joinCode string) (string, error) {
	key, err := DeriveKey(joinCode)
	if err != nil {
		return "", err
	}
	mac := sha256.Sum256(append(key, []byte("proof")...))
	return base64.RawURLEncoding.EncodeToString(mac[:16]), nil
}

// VerifyProof checks a proof token against the join code.
func VerifyProof(joinCode, proof string) bool {
	want, err := ProofToken(joinCode)
	if err != nil {
		return false
	}
	return want == proof
}
