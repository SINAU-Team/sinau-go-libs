package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
)

func HashPassword(p string) (string, error) {
	salt := make([]byte, 16)
	_, err := rand.Read(salt)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(append(salt, []byte(p)...))
	return base64.StdEncoding.EncodeToString(salt) + "." + base64.StdEncoding.EncodeToString(h[:]), nil
}

func VerifyPassword(hash, p string) (bool, error) {
	parts := []byte(hash)
	i := -1
	for idx, b := range parts {
		if b == '.' {
			i = idx
			break
		}
	}
	if i == -1 {
		return false, errors.New("invalid hash")
	}
	saltEnc := string(parts[:i])
	hashEnc := string(parts[i+1:])
	salt, err := base64.StdEncoding.DecodeString(saltEnc)
	if err != nil {
		return false, err
	}
	want, err := base64.StdEncoding.DecodeString(hashEnc)
	if err != nil {
		return false, err
	}
	h := sha256.Sum256(append(salt, []byte(p)...))
	return base64.StdEncoding.EncodeToString(h[:]) == base64.StdEncoding.EncodeToString(want), nil
}
