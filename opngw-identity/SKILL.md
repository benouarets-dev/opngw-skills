---
name: opngw-identity
description: "Verify the signed X-Opngw-Identity header in an application behind opngw, in Node.js, Python, Go, Rust or any other language, and authorize by scope, subject and tenant. Use when writing authentication middleware for a service behind the opngw gateway or debugging a rejected identity header."
license: AGPL-3.0-only (text), MIT (code examples and starters)
metadata:
  version: "0.1.14"
---

# Verify the identity header

For authenticated routes the gateway sends `X-Opngw-Identity`, a compact JWS (EdDSA), valid for 60
seconds. Verify it on every request.

## Format

Header: `{"alg": "EdDSA", "typ": "opngw-identity+jwt", "kid": "…"}`

| Claim | Meaning |
|---|---|
| `iss` | Always `opngw` |
| `aud` | Pool id with a control plane, pool name with a standalone gateway |
| `sub` | `key:<id>` for API keys, the token's `sub` (or the client id) for OAuth |
| `tenant` | Tenant id (absent with a standalone gateway) |
| `issuer` | OAuth only: issuer of the token; `sub` is unique per issuer |
| `organization` | OAuth only: organization the token is for (`org_id`) |
| `permissions` | OAuth only: permissions of the person (list), left out if there are none |
| `auth_method` | `api_key` or `oauth` |
| `key_id`, `client_id` | API key or OAuth client |
| `scopes` | Granted scopes, a list |
| `iat`, `exp` | Issued, expires |
| `jti`, `request_id` | Token id, request id (equals `X-Request-Id`) |

No e-mail addresses or names. If the application needs a profile, store it under `sub` (together
with `tenant`).

## Checks, all of them

1. `alg` is exactly `EdDSA` and `typ` is `opngw-identity+jwt`. Never take the algorithm from the
   token alone.
2. The key with that `kid` is in the JWKS, `kty` `OKP`, `crv` `Ed25519`, and the signature verifies.
3. `iss` is `opngw` and `aud` is **your** pool. Without the audience check a header of another
   service is accepted.
4. `exp` is in the future, `iat` is not (5 seconds of clock skew).
5. `sub` is present.

Reject with `401`. Then authorize with `scopes`, `sub` and `tenant`; reject with `403`.

## Keys

`https://<gateway>/.well-known/opngw/jwks.json` on any gateway lists the keys of all gateways. Cache
the set for at most five minutes. On an unknown `kid` fetch again, at most every ten seconds, then
reject. Use https and verify the certificate; with a private CA add that CA instead of turning the
verification off.

## Code

With an opngw SDK use its verifier (EdDSA, kid, issuer, audience, exp/nbf/iat with 5 s leeway, a
JWKS cache that refetches an unknown kid at most every 30 s): TypeScript `verifyIdentity` /
`identityOf(request, { keys: remoteIdentityKeys(url), audience })`, Go
`opngw.IdentityOf(r, opngw.VerifyIdentityOptions{Keys: &opngw.RemoteIdentityKeys{URL: url},
Audience: …})`, Python `opngw.verify_identity(header, keys=opngw.RemoteIdentityKeys(url),
audience=…)`, Rust `opngw::identity::verify_identity` (feature `identity`), C#
`await Identity.VerifyAsync(header, new VerifyIdentityOptions { Keys = new RemoteIdentityKeys(url),
Audience = … })` (ASP.NET Core: `request.IdentityOfAsync(options)`), Java
`Identity.of(request::getHeader, VerifyIdentityOptions.of(new RemoteIdentityKeys(url), audience))`
(or `Identity.verify(token, options)`). Without the SDK:

Tested verifiers are in the skill `opngw-app`:

| Language | File | Dependencies |
|---|---|---|
| Node.js | `assets/node/identity.mjs` | `jose` |
| Python | `assets/python/identity.py` | `PyJWT[crypto]` |
| Go | `assets/go/identity.go` | none |

Shortest form in Node.js:

```js
import { createRemoteJWKSet, jwtVerify } from "jose"

const jwks = createRemoteJWKSet(new URL(process.env.OPNGW_JWKS_URL))

export async function identity(req) {
  const { payload } = await jwtVerify(req.headers["x-opngw-identity"], jwks, {
    issuer: "opngw",
    audience: process.env.OPNGW_POOL_ID,
    algorithms: ["EdDSA"],
    typ: "opngw-identity+jwt",
    requiredClaims: ["sub", "iat", "exp"],
    clockTolerance: 5,
  })
  return payload
}
```

Rust: the crate `opngw-identity` of the repository is the reference verifier (AGPL-3.0-only):
`opngw_identity::verify(header, &jwks, pool_id, unix_now)`.

Other languages: any JOSE library with EdDSA. Check that it enforces the algorithm, `typ` (often not
by default) and the audience.

## Next.js and other frameworks

Verify in the server code that reads or changes data (route handlers, Server Actions, loaders), not
only in middleware. Never pass the header on to the browser. A service calling another one **through
the gateway** uses its own API key; the incoming identity header is bound to one pool and cannot be
forwarded.

## Test it

Cover: no header, garbage, wrong audience, expired, unknown `kid`, missing scope, valid. The local
gateway from `opngw-app` produces real headers.

| Symptom | Cause |
|---|---|
| Every request is `401` from the application | `OPNGW_POOL_ID` is the name instead of the id (or the other way round), or the JWKS cannot be fetched |
| TLS error fetching the JWKS | Private CA missing (`OPNGW_CA_FILE`) |
| Works, then `401` after a new gateway joined | JWKS cached too long |
| No header at all | Public route, or the request did not come through the gateway |
| Expired at once | Clocks differ; use NTP |
