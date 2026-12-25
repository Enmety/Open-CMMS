package backup

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/argon2"
)

const (
	magic      = "CMMSENC1"
	saltLen    = 16
	nonceLen   = 12
	argonTime  = 1
	argonMem   = 64 * 1024
	argonLanes = 4
	keyLen     = 32
)

var ErrBadPassphrase = errors.New("wrong passphrase or corrupt backup")

func Seal(passphrase string, plaintext []byte) ([]byte, error) {
	if len(passphrase) < 8 {
		return nil, fmt.Errorf("passphrase must be at least 8 characters")
	}
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	key := argon2.IDKey([]byte(passphrase), salt, argonTime, argonMem, argonLanes, keyLen)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, nonceLen)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	sealed := gcm.Seal(nil, nonce, plaintext, []byte(magic))
	out := make([]byte, 0, len(magic)+saltLen+nonceLen+len(sealed))
	out = append(out, magic...)
	out = append(out, salt...)
	out = append(out, nonce...)
	out = append(out, sealed...)
	return out, nil
}

func Open(passphrase string, blob []byte) ([]byte, error) {
	if len(blob) < len(magic)+saltLen+nonceLen+16 {
		return nil, ErrBadPassphrase
	}
	if string(blob[:len(magic)]) != magic {
		return nil, ErrBadPassphrase
	}
	salt := blob[len(magic) : len(magic)+saltLen]
	nonce := blob[len(magic)+saltLen : len(magic)+saltLen+nonceLen]
	sealed := blob[len(magic)+saltLen+nonceLen:]
	key := argon2.IDKey([]byte(passphrase), salt, argonTime, argonMem, argonLanes, keyLen)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, nonce, sealed, []byte(magic))
	if err != nil {
		return nil, ErrBadPassphrase
	}
	return plain, nil
}

func Marshal(v any) ([]byte, error) { return json.Marshal(v) }

func Unmarshal(raw []byte, dest any) error { return json.Unmarshal(raw, dest) }

func ReadAll(r io.Reader, limit int64) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r, limit))
}
