// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

// Signs people in with a user directory of opngw (OpenID Connect, code flow with PKCE).
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type app struct {
	origin   string
	api      string
	provider *oidc.Provider
	verifier *oidc.IDTokenVerifier
	oauth    oauth2.Config
	sealer   *Sealer
	// Endpoint of the directory that signs out.
	endSession string
}

func required(name string) string {
	value := os.Getenv(name)
	if value == "" {
		slog.Error("setting is missing", "name", name)
		os.Exit(1)
	}
	return value
}

func main() {
	ctx := context.Background()
	origin := strings.TrimRight(required("APP_ORIGIN"), "/")
	sealer, err := NewSealer(required("SESSION_SECRET"), strings.HasPrefix(origin, "https://"))
	if err != nil {
		slog.Error("session secret", "error", err)
		os.Exit(1)
	}
	provider, err := oidc.NewProvider(ctx, required("OIDC_ISSUER"))
	if err != nil {
		slog.Error("user directory", "error", err)
		os.Exit(1)
	}
	a := &app{
		origin: origin, api: required("API_URL"), provider: provider, sealer: sealer,
		oauth: oauth2.Config{
			ClientID: required("OIDC_CLIENT_ID"), ClientSecret: required("OIDC_CLIENT_SECRET"),
			Endpoint: provider.Endpoint(), RedirectURL: origin + "/auth/callback",
			// Scopes of your API are registered for the application in the console.
			Scopes: []string{oidc.ScopeOpenID, "profile", "email", oidc.ScopeOfflineAccess},
		},
	}
	var discovery struct {
		EndSession string `json:"end_session_endpoint"`
	}
	if err := provider.Claims(&discovery); err != nil {
		slog.Error("user directory", "error", err)
		os.Exit(1)
	}
	a.endSession = discovery.EndSession
	a.verifier = provider.Verifier(&oidc.Config{ClientID: a.oauth.ClientID, SupportedSigningAlgs: []string{oidc.ES256}})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok\n")) })
	mux.HandleFunc("GET /auth/login", a.login)
	mux.HandleFunc("GET /auth/callback", a.callback)
	mux.HandleFunc("POST /auth/sign-out", a.signOut)
	mux.HandleFunc("GET /{$}", a.home)
	mux.HandleFunc("GET /orders", a.orders)
	address := os.Getenv("ADDRESS")
	if address == "" {
		address = "127.0.0.1:3100"
	}
	server := &http.Server{Addr: address, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	slog.Info("listening", "address", address)
	slog.Error("stopped", "error", server.ListenAndServe())
}

func random() string {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(bytes)
}

// Only paths of this application: //host and /\host lead elsewhere.
func local(path string) string {
	if strings.HasPrefix(path, "/") && !strings.HasPrefix(path, "//") && !strings.HasPrefix(path, "/\\") {
		return path
	}
	return "/"
}

// login sends the browser to the sign-in pages.
func (a *app) login(w http.ResponseWriter, r *http.Request) {
	pending := Pending{
		Verifier: oauth2.GenerateVerifier(), State: random(), Nonce: random(),
		Next: local(r.URL.Query().Get("next")), Expires: time.Now().Add(pendingAge),
	}
	if err := a.sealer.Set(w, pendingName, pending, pendingAge); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, a.oauth.AuthCodeURL(pending.State,
		oauth2.S256ChallengeOption(pending.Verifier), oidc.Nonce(pending.Nonce)), http.StatusFound)
}

// callback: the browser comes back with a code.
func (a *app) callback(w http.ResponseWriter, r *http.Request) {
	var pending Pending
	if !a.sealer.Get(r, pendingName, &pending) || time.Now().After(pending.Expires) {
		http.Redirect(w, r, "/auth/login", http.StatusFound)
		return
	}
	a.sealer.Clear(w, pendingName)
	session, err := a.exchange(r, pending)
	if err != nil {
		// E.g. access_denied: not a member of an organization.
		slog.Warn("sign-in failed", "error", err)
		http.Redirect(w, r, "/?error=sign-in", http.StatusFound)
		return
	}
	if err := a.sealer.Set(w, sessionName, session, sessionAge); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, pending.Next, http.StatusFound)
}

func (a *app) exchange(r *http.Request, pending Pending) (*Session, error) {
	query := r.URL.Query()
	// The answer must be for this sign-in and from this directory (RFC 9207).
	if query.Get("state") != pending.State || query.Get("iss") != a.issuer() {
		return nil, errors.New("answer does not belong to this sign-in")
	}
	if code := query.Get("error"); code != "" {
		return nil, errors.New(code)
	}
	token, err := a.oauth.Exchange(r.Context(), query.Get("code"), oauth2.VerifierOption(pending.Verifier))
	if err != nil {
		return nil, err
	}
	return a.session(r.Context(), token, pending.Nonce, nil)
}

func (a *app) issuer() string {
	var discovery struct {
		Issuer string `json:"issuer"`
	}
	_ = a.provider.Claims(&discovery)
	return discovery.Issuer
}

// session checks the ID token. A refresh has no nonce, and before fills what it leaves out.
func (a *app) session(ctx context.Context, token *oauth2.Token, nonce string, before *Session) (*Session, error) {
	raw, _ := token.Extra("id_token").(string)
	id, err := a.verifier.Verify(ctx, raw)
	if err != nil {
		return nil, err
	}
	if before == nil && id.Nonce != nonce {
		return nil, errors.New("nonce does not match")
	}
	if before != nil && id.Subject != before.Subject {
		return nil, errors.New("another person")
	}
	var claims struct {
		Name    string `json:"name"`
		OrgID   string `json:"org_id"`
		OrgName string `json:"org_name"`
	}
	if err := id.Claims(&claims); err != nil {
		return nil, err
	}
	return &Session{
		Subject: id.Subject, Name: claims.Name, OrgID: claims.OrgID, OrgName: claims.OrgName,
		AccessToken: token.AccessToken, RefreshToken: token.RefreshToken, Expires: token.Expiry,
	}, nil
}

// current is the signed-in person, or nil. Expiring tokens are renewed; refresh tokens rotate, so the
// new session is stored before anything else.
func (a *app) current(w http.ResponseWriter, r *http.Request) *Session {
	var session Session
	if !a.sealer.Get(r, sessionName, &session) {
		return nil
	}
	if time.Until(session.Expires) > time.Minute {
		return &session
	}
	expired := &oauth2.Token{RefreshToken: session.RefreshToken, Expiry: time.Unix(1, 0)}
	token, err := a.oauth.TokenSource(r.Context(), expired).Token()
	if err == nil {
		var renewed *Session
		if renewed, err = a.session(r.Context(), token, "", &session); err == nil {
			if err = a.sealer.Set(w, sessionName, renewed, sessionAge); err == nil {
				return renewed
			}
		}
	}
	slog.Info("sign-in ended", "error", err)
	a.sealer.Clear(w, sessionName)
	return nil
}

// signOut signs out here and at the directory. POST with the own origin only, so no other page can.
func (a *app) signOut(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != a.origin {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	a.sealer.Clear(w, sessionName)
	query := url.Values{"client_id": {a.oauth.ClientID}, "post_logout_redirect_uri": {a.origin + "/"}}
	http.Redirect(w, r, a.endSession+"?"+query.Encode(), http.StatusSeeOther)
}

var page = template.Must(template.New("page").Parse(`<!doctype html><html lang="en"><meta charset="utf-8">
<title>App</title>{{if .}}<p>{{.Name}}{{if .OrgName}} ({{.OrgName}}){{end}}</p><a href="/orders">Orders</a>
<form action="/auth/sign-out" method="post"><button>Sign out</button></form>
{{else}}<a href="/auth/login">Sign in</a>{{end}}</html>`))

func (a *app) home(w http.ResponseWriter, r *http.Request) {
	session := a.current(w, r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = page.Execute(w, session)
}

// orders calls the API behind the gateway as the signed-in person.
func (a *app) orders(w http.ResponseWriter, r *http.Request) {
	session := a.current(w, r)
	if session == nil {
		http.Redirect(w, r, "/auth/login?next=/orders", http.StatusFound)
		return
	}
	request, err := http.NewRequestWithContext(r.Context(), http.MethodGet, a.api+"/orders", nil)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	request.Header.Set("Authorization", "Bearer "+session.AccessToken)
	response, err := (&http.Client{Timeout: 10 * time.Second}).Do(request)
	if err != nil {
		http.Error(w, "the API is not reachable", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write([]byte("The API answered " + response.Status + "\n"))
}
