package secure

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	Memory     = 64 * 1024
	Iterations = 3
)

func Token() string { return base64.RawURLEncoding.EncodeToString(Random(32)) }

func Random(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return b
}

func Digest(s string) string {
	b := sha256.Sum256([]byte(s))
	return hex.EncodeToString(b[:])
}

func Derive(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, Iterations, Memory, 1, 32)
}

func HashPassword(password string) string {
	salt := Random(16)
	return "argon2id-v1$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(Derive(password, salt))
}

func CheckPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 3 || parts[0] != "argon2id-v1" {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil || len(salt) != 16 {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil || len(expected) != 32 {
		return false
	}
	return subtle.ConstantTimeCompare(Derive(password, salt), expected) == 1
}

type Vault struct {
	aead cipher.AEAD
	ID   string
}

func NewVault(key []byte) (*Vault, error) {
	if len(key) != 32 {
		return nil, errors.New("密钥必须是 32 字节")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	h := sha256.Sum256(key)
	return &Vault{aead: aead, ID: hex.EncodeToString(h[:8])}, nil
}

func (v *Vault) Seal(value, purpose string) []byte {
	return v.aead.Seal(nil, nil, []byte(value), []byte("servego:v1:"+purpose))
}

func (v *Vault) Open(value []byte, purpose string) (string, error) {
	plain, err := v.aead.Open(nil, nil, value, []byte("servego:v1:"+purpose))
	if err != nil {
		return "", fmt.Errorf("凭据解密失败: %w", err)
	}
	return string(plain), nil
}
