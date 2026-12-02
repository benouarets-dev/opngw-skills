// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

package main

import (
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	leeway   = 5 * time.Second
	maxAge   = 5 * time.Minute
	cooldown = 10 * time.Second
)

// Identity holds the verified claims of the X-Opngw-Identity header.
type Identity struct {
	Issuer   string `json:"iss"`
	Audience string `json:"aud"`
	Subject  string `json:"sub"`
	// Issuer of an OAuth token; Subject is unique per issuer only.
	TokenIssuer string `json:"issuer"`
	// Organization and permissions of people of a user directory.
	Organization string   `json:"organization"`
	Permissions  []string `json:"permissions"`
	Tenant       string   `json:"tenant"`
	AuthMethod   string   `json:"auth_method"`
	Scopes       []string `json:"scopes"`
	IssuedAt     int64    `json:"iat"`
	ExpiresAt    int64    `json:"exp"`
}

// Verifier checks identity headers (EdDSA JWS of the gateway).
type Verifier struct {
	url, audience string
	client        *http.Client

	mu      sync.Mutex
	keys    map[string]ed25519.PublicKey
	fetched time.Time
}

func newVerifier() (*Verifier, error) {
	url, audience := os.Getenv("OPNGW_JWKS_URL"), os.Getenv("OPNGW_POOL_ID")
	if !strings.HasPrefix(url, "https://") || audience == "" {
		return nil, errors.New("OPNGW_JWKS_URL must be https and OPNGW_POOL_ID must be set")
	}
	config := &tls.Config{MinVersion: tls.VersionTLS12}
	if file := os.Getenv("OPNGW_CA_FILE"); file != "" {
		pem, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		config.RootCAs = x509.NewCertPool()
		if !config.RootCAs.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("%s: no certificate", file)
		}
	}
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: config}}
	return &Verifier{url: url, audience: audience, client: client}, nil
}

func (v *Verifier) key(kid string) (ed25519.PublicKey, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	age := time.Since(v.fetched)
	if key, ok := v.keys[kid]; ok && age <= maxAge {
		return key, nil
	}
	if age > cooldown {
		if err := v.fetch(); err != nil {
			return nil, err
		}
	}
	if key, ok := v.keys[kid]; ok {
		return key, nil
	}
	return nil, errors.New("unknown key")
}

func (v *Verifier) fetch() error {
	res, err := v.client.Get(v.url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var set struct {
		Keys []struct{ Kid, Kty, Crv, X string }
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("JWKS: %s", res.Status)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&set); err != nil {
		return err
	}
	keys := map[string]ed25519.PublicKey{}
	for _, k := range set.Keys {
		x, err := base64.RawURLEncoding.DecodeString(k.X)
		if err == nil && k.Kty == "OKP" && k.Crv == "Ed25519" && len(x) == ed25519.PublicKeySize {
			keys[k.Kid] = x
		}
	}
	v.keys, v.fetched = keys, time.Now()
	return nil
}

func decode(part string, into any) error {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, into)
}

// Verify returns the identity of a header value or why it is not acceptable.
func (v *Verifier) Verify(header string) (*Identity, error) {
	parts := strings.Split(header, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed")
	}
	var head struct{ Alg, Typ, Kid string }
	if err := decode(parts[0], &head); err != nil {
		return nil, err
	}
	if head.Alg != "EdDSA" || head.Typ != "opngw-identity+jwt" {
		return nil, errors.New("wrong algorithm or type")
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, err
	}
	key, err := v.key(head.Kid)
	if err != nil {
		return nil, err
	}
	if !ed25519.Verify(key, []byte(parts[0]+"."+parts[1]), signature) {
		return nil, errors.New("invalid signature")
	}
	var id Identity
	if err := decode(parts[1], &id); err != nil {
		return nil, err
	}
	now := time.Now()
	switch {
	case id.Issuer != "opngw" || id.Audience != v.audience || id.Subject == "":
		return nil, errors.New("wrong issuer, audience or subject")
	case id.IssuedAt == 0 || now.Add(leeway).Before(time.Unix(id.IssuedAt, 0)):
		return nil, errors.New("issued in the future")
	case now.Add(-leeway).After(time.Unix(id.ExpiresAt, 0)):
		return nil, errors.New("expired")
	}
	return &id, nil
}
