package security

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type Claims struct {
	UserID         string   `json:"user_id"`
	UserSchoolID   string   `json:"user_school_id,omitempty"`
	SchoolID       string   `json:"school_id,omitempty"`
	UserSchoolRole string   `json:"user_school_role,omitempty"`
	RoleID         int      `json:"role_id,omitempty"`
	DetailStudent  string   `json:"detail_student,omitempty"`
	DetailTeacher  string   `json:"detail_teacher,omitempty"`
	Audience       string   `json:"aud,omitempty"`
	Scopes         []string `json:"scp,omitempty"`
	IssuedAt       int64    `json:"iat"`
	ExpiresAt      int64    `json:"exp,omitempty"`
}

func base64urlEncode(b []byte) string {
	s := base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(b)
	return s
}

func base64urlDecode(s string) ([]byte, error) {
	return base64.URLEncoding.WithPadding(base64.NoPadding).DecodeString(s)
}

func Sign(secret string, c Claims) (string, error) {
	header := map[string]string{"alg": "HS256", "typ": "JWT"}
	hb, _ := json.Marshal(header)
	if c.IssuedAt == 0 {
		c.IssuedAt = time.Now().Unix()
	}
	pb, _ := json.Marshal(c)
	hEnc := base64urlEncode(hb)
	pEnc := base64urlEncode(pb)
	msg := hEnc + "." + pEnc
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(msg))
	sig := mac.Sum(nil)
	sEnc := base64urlEncode(sig)
	return msg + "." + sEnc, nil
}

func Parse(secret, token string, out *Claims) error {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return errors.New("invalid token")
	}
	msg := parts[0] + "." + parts[1]
	sig, err := base64urlDecode(parts[2])
	if err != nil {
		return err
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(msg))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return errors.New("invalid signature")
	}
	pb, err := base64urlDecode(parts[1])
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(pb))
	if err := dec.Decode(out); err != nil {
		return err
	}
	if out.ExpiresAt != 0 && time.Now().Unix() > out.ExpiresAt {
		return errors.New("token expired")
	}
	return nil
}

func SignWithTTL(secret string, c Claims, ttl time.Duration) (string, error) {
	if c.IssuedAt == 0 {
		c.IssuedAt = time.Now().Unix()
	}
	if ttl > 0 {
		c.ExpiresAt = time.Now().Add(ttl).Unix()
	}
	return Sign(secret, c)
}
