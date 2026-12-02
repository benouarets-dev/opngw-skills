// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

package main

import (
	"cmp"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"slices"
	"sync"
	"time"
)

type item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, status int, code string) {
	respond(w, status, map[string]string{"error": code})
}

// protected calls next with the verified caller; an empty scope needs none.
func protected(v *Verifier, scope string, next func(http.ResponseWriter, *http.Request, *Identity)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := v.Verify(r.Header.Get("X-Opngw-Identity"))
		if err != nil {
			fail(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if scope != "" && !slices.Contains(id.Scopes, scope) {
			fail(w, http.StatusForbidden, "insufficient_scope")
			return
		}
		next(w, r, id)
	}
}

func main() {
	verifier, err := newVerifier()
	if err != nil {
		log.Fatal(err)
	}
	var mu sync.Mutex
	items := []item{{1, "first"}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		respond(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/me", protected(verifier, "", func(w http.ResponseWriter, _ *http.Request, id *Identity) {
		respond(w, http.StatusOK, map[string]any{"sub": id.Subject, "auth_method": id.AuthMethod, "scopes": id.Scopes})
	}))
	mux.HandleFunc("GET /api/items", protected(verifier, "items:read", func(w http.ResponseWriter, _ *http.Request, _ *Identity) {
		mu.Lock()
		defer mu.Unlock()
		respond(w, http.StatusOK, items)
	}))
	mux.HandleFunc("POST /api/items", protected(verifier, "items:write", func(w http.ResponseWriter, r *http.Request, _ *Identity) {
		var in struct{ Name string }
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
			fail(w, http.StatusBadRequest, "bad_request")
			return
		}
		if in.Name == "" || len(in.Name) > 100 {
			fail(w, http.StatusUnprocessableEntity, "invalid_name")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		items = append(items, item{len(items) + 1, in.Name})
		respond(w, http.StatusCreated, items[len(items)-1])
	}))
	// Unknown paths need an identity too, so they reveal nothing.
	mux.HandleFunc("/", protected(verifier, "", func(w http.ResponseWriter, _ *http.Request, _ *Identity) {
		fail(w, http.StatusNotFound, "not_found")
	}))

	address := cmp.Or(os.Getenv("HOST"), "127.0.0.1") + ":" + cmp.Or(os.Getenv("PORT"), "8000")
	server := &http.Server{Addr: address, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Println("listening on", address)
	log.Fatal(server.ListenAndServe())
}
