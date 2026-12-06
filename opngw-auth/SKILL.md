---
name: opngw-auth
description: "Let callers into APIs behind opngw with API keys or OAuth/OIDC access tokens: route access rules, scopes, creating and rotating keys, signing people in with a user directory (OpenID Connect), connecting another identity provider, token introspection. Use for 401 or 403 from the gateway, new API consumers, or protecting a route."
license: AGPL-3.0-only (text), MIT (code examples and starters)
metadata:
  version: "0.1.14"
---

# Authentication of callers

Every route names who may call it. The gateway checks the credential, removes it and forwards a
signed identity (`opngw-identity`).

| Caller | `access` |
|---|---|
| Services, scripts, partners | `api_key: { scopes: ["orders:read"] }` |
| People of a user directory of opngw, or users and services of another identity provider | `oauth: { directory: customers, scopes: ["orders.read"] }` |
| Both | Both entries; either is accepted |
| Everyone | `public: true` |

```yaml
format: 1
pools:
  - { name: orders, targets: ["10.0.0.5:8080"] }
apis:
  - { name: Orders }
routes:
  - api: Orders
    prefix: /orders
    pool: orders
    access:
      api_key: { scopes: ["orders:read"] }
      oauth: { directory: customers, scopes: ["orders.read"] }
  - api: Orders
    prefix: /orders/status
    pool: orders
    access: { public: true }
    rate_limits: [{ key: ip, requests: 30, window_seconds: 60 }]
```

All listed scopes are required; `scopes: []` accepts any valid credential. Methods are not part of a
route: separate reading from writing by scope in the application, or with a firewall rule on
`http.method`.

## API keys

Created in the console (tenant → API keys) or with a token holding `config:write`. The key is shown
once and works at once, without a deployment.

```sh
curl -s -X POST "$OPNGW_URL/api/v1/tenants/$TENANT/api-keys" \
  -H "Authorization: Bearer $OPNGW_TOKEN" -H "Content-Type: application/json" \
  -d '{"name": "billing service", "scopes": ["orders:read"], "expires_in_days": 90}'
```

- Clients send `X-Api-Key: opngw_live_…` or `Authorization: Bearer opngw_live_…`, never in the URL.
- One key per consumer, so usage and revocation stay separate.
- Rotate with `POST /api/v1/tenants/{tenant}/api-keys/{id}/rotate` and `{"overlap_hours": 24}`; the
  old key works during the overlap. `DELETE /api/v1/tenants/{tenant}/api-keys/{id}` revokes at once.
- Write the key from the response straight into a secret store; do not print or commit it.

## People sign in: user directory

opngw can sign people in itself, on sign-in pages at a domain of the tenant (`https://id.example.com`). Use it
for new applications unless they already have an identity provider. Set up in the console (tenant → Identity →
User directories): domain proven by DNS, an application with its redirect URIs, people by invitation or, if switched on,
sign-up. Password reset, authenticator app, recovery codes and the account page are part of it: do not build them.
Through the API: `/tenants/{tenant}/realms` (`opngw-api`).

Copy a starter for the application (MIT):

| Starter | Uses | Start |
|---|---|---|
| `assets/nextjs` | Next.js App Router, `openid-client`, `jose` | `pnpm install && pnpm dev` with the variables of `env.example` in `.env.local` |
| `assets/go` | `go-oidc`, `x/oauth2`, standard library | `go run .` with the same variables |

Both keep the tokens in an encrypted cookie, renew them, call an API behind the gateway as the person, and sign
out here and at the directory. Register `<APP_ORIGIN>/auth/callback` as redirect URI and `<APP_ORIGIN>/` as
address after signing out. Generate `SESSION_SECRET` with `openssl rand -base64 32` and keep `.env*` out of the
repository. In Next.js, pages cannot set cookies: the starter renews tokens in `proxy.ts`, keep that.

Otherwise use any OpenID Connect library with the discovery document
`https://id.example.com/.well-known/openid-configuration`:

- Authorization code with **PKCE S256**, also with a client secret. Redirect URIs are compared exactly.
- Scopes `openid profile email offline_access` plus the API scopes registered for the application.
- Keep tokens on the server in an encrypted, `HttpOnly` session cookie; do not hand them to browser code.
- Send the access token (10 minutes) as `Authorization: Bearer` to routes with
  `oauth: { directory: <name of the user directory>, scopes: [...] }`. No JWKS or audience to configure.
- Refresh tokens rotate. Store the new one; using an old one ends the sign-in (applications with a secret have
  30 seconds for parallel requests).
- People are identified by `iss` + `sub`, never by e-mail address.
- Services: an application of the kind `service` with `client_credentials`.

Customers that are organizations (B2B) are part of it: do not build teams, invitations or roles. In the console
(or, for a hosted application, with `roles`, `groups` and `attributes` on its `kind: oidc` resource; `opngw-app`)
define roles with permissions, create the organization, invite its first member; members invite each other on
the account page. With *Organizations* switched on for the application, tokens carry `org_id`, `roles` and
`permissions`, and routes can require them:
`access: { oauth: { directory: customers, permissions: ["invoices:read"], organization: true } }`.

To manage people from the backend (invite, create organizations, members, disable, export, delete) use the
management API with a token holding `people:manage`: `/api/v1/tenants/{tenant}/realms/{realm}/users`,
`/invitations`, `/organizations` (`opngw-api`). Never from browser code. A hosted application gets its own
token from a `kind: management_access` resource (ADR-0138, `opngw-app`) instead of a personal one.

The application scopes every query by `issuer` + `organization` from the identity header. `organization=<id>` in
the authorization request asks for one; without it people choose.

Sign-in with another OpenID Connect provider (Google, Entra ID, Keycloak, …) on the directory's own
pages: the operator lists the provider's hosts in `[login] oidc_upstream_hosts` of `control.toml`;
register `https://id.example.com/federation/callback` at the provider (code flow with PKCE S256,
`client_secret_post` for a secret) and add issuer, client id and secret in the console (directory →
Identity providers). People keep their subject in the directory, so applications change nothing. An
existing e-mail address never links an account: link it under People, or let sign-up create it when
the provider confirms the address. Single sign-on per customer organization is not available yet.

## Other identity providers: token issuer

A token issuer (`directory` in the API) describes the identity provider whose access tokens are accepted:

```sh
curl -s -X POST "$OPNGW_URL/api/v1/tenants/$TENANT/directories" \
  -H "Authorization: Bearer $OPNGW_TOKEN" -H "Content-Type: application/json" \
  -d '{"name": "customers", "issuer": "https://login.example.com/",
       "jwks_uri": "https://login.example.com/.well-known/jwks.json",
       "audiences": ["api://orders"]}'
```

- `issuer` must equal the token's `iss` exactly, including a trailing slash. Copy issuer and JWKS URI
  from the provider's discovery document.
- The token must be an **access token** for one of the `audiences`, not an ID token.
- Accepted algorithms: RS256, ES256, EdDSA. Scopes come from `scope` or `scp`.
- Opaque tokens: add `"introspection": {"endpoint": "…", "client_id": "…", "client_secret": "…"}`.
  The secret is sealed and needs `[pki]` in the control plane.
- Identity providers with a private CA: `idp_ca` in the node's `gateway.toml`.

With another identity provider, a browser application obtains
its access token from the identity provider (authorization code with PKCE) and sends it as
`Authorization: Bearer`; the route needs `cors` with `headers: [authorization]`.

## Errors

| Answer | Meaning | Do |
|---|---|---|
| `401` `unauthorized`, `WWW-Authenticate: Bearer realm="opngw"` | No credential | Send one; check the route's `access` |
| `401` with `error="invalid_token"` | Unknown, expired, revoked or wrong issuer or audience | Compare `iss`, `aud`, `exp` with the token issuer. The reason is not revealed to the client |
| `403` `insufficient_scope` | Valid, but a scope is missing | Grant the scope, or correct the route |
| `403` `insufficient_permission` | The person lacks a permission | Give a role with it; counts from the next token (10 minutes, or refresh) |
| `403` `organization_required` | The token is for no organization | Switch organizations on for the application, sign in again |
| `404` `no_route` | No route for host and path, or not deployed | `opngw-operations` |

Do not "fix" a 401 with `public: true`.

## Not this skill

People signing in to the **console** (passkeys, OpenID Connect and SAML single sign-on, verified domains with
just-in-time members, roles by group, SCIM provisioning) are managed in the console by organization owners and admins, not through
`opngw.yaml`.
