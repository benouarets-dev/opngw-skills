// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

// Session is who is signed in, with the tokens. It lives in an encrypted cookie; browser code never
// sees it.
type Session struct {
	Subject      string    `json:"sub"`
	Name         string    `json:"name,omitempty"`
	OrgID        string    `json:"org_id,omitempty"`
	OrgName      string    `json:"org_name,omitempty"`
	AccessToken  string    `json:"access"`
	RefreshToken string    `json:"refresh,omitempty"`
	Expires      time.Time `json:"exp"`
}

// Pending is a started sign-in, until the browser comes back.
type Pending struct {
	Verifier string    `json:"verifier"`
	State    string    `json:"state"`
	Nonce    string    `json:"nonce"`
	Next     string    `json:"next"`
	Expires  time.Time `json:"exp"`
}

const (
	sessionName = "session"
	pendingName = "sign-in"
	sessionAge  = 30 * 24 * time.Hour
	pendingAge  = 30 * time.Minute
)

// Sealer encrypts cookies (AES-256-GCM); the name is authenticated, so one cannot replace the other.
type Sealer struct {
	aead   cipher.AEAD
	secure bool
}

// NewSealer takes 32 bytes in base64.
func NewSealer(secret string, secure bool) (*Sealer, error) {
	key, err := base64.StdEncoding.DecodeString(secret)
	if err != nil || len(key) != 32 {
		return nil, errors.New("SESSION_SECRET is not 32 bytes in base64")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	return &Sealer{aead, secure}, err
}

// Without https (development only) browsers do not accept the prefix.
func (s *Sealer) cookie(name string) string {
	if s.secure {
		return "__Host-" + name
	}
	return name
}

// Set stores value in an encrypted cookie.
func (s *Sealer) Set(w http.ResponseWriter, name string, value any, age time.Duration) error {
	plain, err := json.Marshal(value)
	if err != nil {
		return err
	}
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	sealed := s.aead.Seal(nonce, nonce, plain, []byte(name))
	http.SetCookie(w, &http.Cookie{
		Name: s.cookie(name), Value: base64.RawURLEncoding.EncodeToString(sealed), Path: "/",
		MaxAge: int(age.Seconds()), HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteLaxMode,
	})
	return nil
}

// Clear deletes a cookie.
func (s *Sealer) Clear(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name: s.cookie(name), Path: "/", MaxAge: -1, HttpOnly: true, Secure: s.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// Get reports whether the cookie exists and was made here.
func (s *Sealer) Get(r *http.Request, name string, value any) bool {
	c, err := r.Cookie(s.cookie(name))
	if err != nil {
		return false
	}
	sealed, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil || len(sealed) < s.aead.NonceSize() {
		return false
	}
	nonce, box := sealed[:s.aead.NonceSize()], sealed[s.aead.NonceSize():]
	plain, err := s.aead.Open(nil, nonce, box, []byte(name))
	return err == nil && json.Unmarshal(plain, value) == nil
}
