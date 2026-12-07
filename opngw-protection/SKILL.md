---
name: opngw-protection
description: "Protect APIs behind opngw: rate limits, quotas, managed WAF rules, custom firewall rules and their expression language, bot scores and challenges, spam heuristics, OpenAPI request validation, CORS and size limits. Use when hardening routes, writing firewall rules, handling 429 or blocked requests, or tuning false positives."
license: AGPL-3.0-only (text), MIT (code examples and starters)
metadata:
  version: "0.1.14"
---

# Protect APIs

Order of a request: limits per address and route → firewall rules → managed WAF (path, query, cookies,
headers) → authentication → rules that read `auth.*` → limits and quotas per credential → request
validation and WAF on the body → target. Introduce
everything that can block in two steps: **observe** (`log`, `monitor`), then **enforce**.

## Baseline for a new API

```yaml
format: 1
pools:
  - { name: app, targets: ["10.0.0.5:8080"], health_check: { path: /healthz } }
apis:
  - { name: App }
routes:
  - api: App
    prefix: /api
    pool: app
    access: { api_key: { scopes: ["items:read"] } }
    rate_limits:
      - { key: ip, requests: 300, window_seconds: 60 }
      - { key: credential, requests: 100, window_seconds: 60 }
      - { key: route, requests: 500, window_seconds: 1 }
    quotas: [{ key: credential, requests: 100000, period: month }]
    max_body_bytes: 1048576
    timeout_ms: 10000
waf:
  mode: monitor
```

After a few days without wrong findings set `mode: block`.

## Rate limits and quotas

- `key: ip` and `key: route` count before authentication (protection against guessing and overload),
  `key: credential` after it.
- Sliding window, at most 5 rules per route; `window_seconds` up to a day. Limits are counted per
  gateway and synchronized within a region.
- Quotas are per UTC day or month over all gateways; a soft limit (a few seconds of traffic can
  exceed it).
- Above the limit: `429`, `{"error":"rate_limited"}`, `Retry-After`, `RateLimit` and
  `RateLimit-Policy`. Clients wait `Retry-After` seconds and retry with jitter.

## Firewall rules

```yaml
format: 1
lists:
  - { name: office, items: ["203.0.113.0/24", "2001:db8::/32"] }
rules:
  - description: admin from the office only
    expression: http.path starts_with "/api/admin" and not ip.src in $office
    action: { type: block }
  - description: writing needs a service key
    expression: http.method in {"POST", "PUT", "PATCH", "DELETE"} and auth.method != "api_key"
    action: { type: block }
  - description: watch automated clients in the shop
    expression: http.path starts_with "/shop" and bot.score < 30
    action: { type: log }
  - description: sign-in attempts per user
    expression: http.path == "/login" and http.method == "POST"
    action: { type: rate_limit, requests: 10, window_seconds: 300, keys: [ip.src, 'http.arg["user"]'] }
```

Rules run in order. `skip` ends all further rules **and the managed WAF** for the request, so use it
only with conditions a client cannot forge (`ip.src`, `bot.verified`, `auth.*`), never headers. A `rules` section replaces all rules of the
tenant. Language: [references/expressions.md](references/expressions.md).

Paths are compared without the version segment, so a rule holds for every version of an API;
`api.version` limits it to one. A rule that reads `auth.*` runs after authentication. `challenge` is for pages people open in a
browser; API clients get `403` `challenge_required`. To protect a single form instead of a route, use a Turnstile widget
(opngw-app, its Turnstile reference): the same proof of work, verified by your server.

## Managed WAF

Categories `sqli`, `xss`, `cmdi`, `lfi`, `ssrf`, `protocol`; modes `off`, `monitor`, `block`. For a
wrong finding add the narrowest exception instead of disabling a category:

```yaml
format: 1
waf:
  mode: block
  exceptions:
    - { rule: xss.tag, path_prefix: /api/articles, location: "body:html" }
```

The security event names `rule` and `location` (`path`, `arg:name`, `cookie:name`, `header:name`,
`body:name`, `headers`).

Forms open to everyone: `spam: { enabled: true, honeypots: [website], duplicates: 3, bursts: 20 }`
inside `waf`; hide the honeypot field from people.

## Request validation

With an OpenAPI 3.x document only documented requests reach the application; `monitor` first, then
`block` (`400`).

```yaml
format: 1
apis:
  - name: App
    schema:
      mode: monitor
      document:
        openapi: 3.1.0
        info: { title: App, version: "1" }
        paths:
          /api/items:
            get: { responses: { "200": { description: ok } } }
```

In a repository use `file: openapi/app.yaml` instead of `document`.

## CORS

Only for browsers on other origins. The gateway answers preflights before authentication.

- List exact origins; `"*"` is not combined with `credentials`.
- Headers such as `authorization` or `x-api-key` must be in `headers`.
- Remove CORS handling from the application; two sources of these headers break browsers.
- With `websockets: true`, the CORS origins also decide who may connect.
