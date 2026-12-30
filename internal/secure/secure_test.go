package secure

import (
	"bytes"
	"testing"
)

func TestVaultAuthenticatesIdentityAndCiphertext(t *testing.T) {
	key := Random(32)
	vault, err := NewVault(key)
	if err != nil {
		t.Fatal(err)
	}
	secret := "-----BEGIN OPENSSH PRIVATE KEY-----\nprivate-content"
	ciphertext := vault.Seal(secret, "credential-a:private_key")
	if bytes.Contains(ciphertext, []byte(secret)) {
		t.Fatal("plaintext leaked")
	}
	if bytes.Equal(ciphertext, vault.Seal(secret, "credential-a:private_key")) {
		t.Fatal("nonce reused")
	}
	plain, err := vault.Open(ciphertext, "credential-a:private_key")
	if err != nil || plain != secret {
		t.Fatalf("roundtrip: %v", err)
	}
	if _, err = vault.Open(ciphertext, "credential-b:private_key"); err == nil {
		t.Fatal("credential substitution accepted")
	}
	ciphertext[len(ciphertext)-1] ^= 1
	if _, err = vault.Open(ciphertext, "credential-a:private_key"); err == nil {
		t.Fatal("tampering accepted")
	}
	other, _ := NewVault(Random(32))
	if _, err = other.Open(vault.Seal(secret, "x"), "x"); err == nil {
		t.Fatal("wrong key accepted")
	}
}

func TestPasswordHash(t *testing.T) {
	hash := HashPassword("correct horse battery staple")
	if !CheckPassword(hash, "correct horse battery staple") {
		t.Fatal("valid password rejected")
	}
	if CheckPassword(hash, "wrong password") || CheckPassword("broken", "anything") {
		t.Fatal("invalid password accepted")
	}
}
