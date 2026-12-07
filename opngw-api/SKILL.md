---
name: opngw-api
description: "Automate opngw through its management API: authentication, conventions, errors and the endpoint list for pools, APIs, routes, API keys, directories, firewall, deployments, certificates, hosted applications, buckets, databases, email sending and routing, logs and audit. Use when opngw.yaml is not enough, for example to create API keys from a script, set application secrets, deploy, roll back, restore or read logs."
license: AGPL-3.0-only (text), MIT (code examples and starters)
metadata:
  version: "0.1.14"
---

# Management API

Prefer `opngw.yaml` (`opngw-config`) for configuration; use the API for what the file does not cover:
API keys, directories, certificates, imports, logs, rollbacks, hosted applications (secrets,
variables, deployments), buckets and access keys, databases and their tokens, restores.

## Conventions

- Base: `$OPNGW_URL/api`, JSON, `Authorization: Bearer $OPNGW_TOKEN`, and the required
  `api-version=1` query parameter on every request. `/api/v1` remains available for compatibility.
- A token reaches `GET /api/token?api-version=1` and `/api/tenants/{tenant}/…` of its tenant, except members
  and single sign-on. Everything else needs a person in the console.
- Errors: `{"error": "<code>", "message": "<text>"}`. `400` invalid input (the message names the
  place), `401` token missing or expired, `403` scope missing, `404` unknown or not visible,
  `409` conflict, `422` rejected by its state.
- Times are RFC 3339, ids are UUIDs. Request bodies up to 64 KiB, OpenAPI documents up to 2 MiB.
- Tenant export and import (`opngw-operations`) act for a signed-in organization owner or admin
  and need the console session; tokens are refused.
- Secrets (keys, EAB keys, webhook secrets) are in the response once.
- Write-only secrets are never returned at all: application secret values and the passwords of
  external container registries (`/tenants/{tenant}/container-registries`, ADR-0167) are set,
  replaced or deleted only.
- Changes land in the draft; `POST …/deployments` puts them live. API keys and directories are
  live at once.

Endpoints: [references/endpoints.md](references/endpoints.md), generated from the code. The exact
schemas of an installation: `GET /api/openapi.json?api-version=1`.

## Recipes

Tenant of the token:

```sh
TENANT=$(curl -sf -H "Authorization: Bearer $OPNGW_TOKEN" "$OPNGW_URL/api/token?api-version=1" | jq -r .tenant_id)
```

Pool id by name (the `aud` of the identity header):

```sh
curl -sf -H "Authorization: Bearer $OPNGW_TOKEN" "$OPNGW_URL/api/tenants/$TENANT/pools?api-version=1" |
  jq -r '.[] | select(.name == "app") | .id'
```

Import an OpenAPI document, dry run first:

```sh
jq -n --slurpfile doc openapi.json --arg pool "$POOL_ID" \
  '{document: $doc[0], pool_id: $pool, version: "1", status: "stable",
    access: {api_key: {scopes: []}}, dry_run: true}' |
  curl -sf -X POST "$OPNGW_URL/api/tenants/$TENANT/apis/import?api-version=1" \
    -H "Authorization: Bearer $OPNGW_TOKEN" -H "Content-Type: application/json" -d @-
```

Pending changes, deploy, roll back:

```sh
curl -sf -H "Authorization: Bearer $OPNGW_TOKEN" "$OPNGW_URL/api/tenants/$TENANT/changes?api-version=1"
curl -sf -X POST -H "Authorization: Bearer $OPNGW_TOKEN" "$OPNGW_URL/api/tenants/$TENANT/deployments?api-version=1"
curl -sf -X POST -H "Authorization: Bearer $OPNGW_TOKEN" \
  "$OPNGW_URL/api/tenants/$TENANT/deployments/$REVISION/rollback?api-version=1"
```

Hosted application: what an environment still needs, set a variable and a secret, deploy:

```sh
APP_URL="$OPNGW_URL/api/tenants/$TENANT/applications/$APP"
curl -sf -H "Authorization: Bearer $OPNGW_TOKEN" "$APP_URL/inputs?api-version=1"
jq -n --arg v "https://shop.example.com" '{value: $v}' |
  curl -sf -X PUT "$APP_URL/variables/production/PUBLIC_URL?api-version=1" \
    -H "Authorization: Bearer $OPNGW_TOKEN" -H "Content-Type: application/json" -d @-
jq -n --rawfile v smtp-password.txt '{value: $v}' |
  curl -sf -X PUT "$APP_URL/secrets/production/smtp-password?api-version=1" \
    -H "Authorization: Bearer $OPNGW_TOKEN" -H "Content-Type: application/json" -d @-
jq -n '{environment: "production"}' |
  curl -sf -X POST "$APP_URL/deployments?api-version=1" \
    -H "Authorization: Bearer $OPNGW_TOKEN" -H "Content-Type: application/json" -d @-
```

Runtime logs (`GET …/applications/{id}/logs`) need `config:deploy`; output may contain personal data.

DNS for an application's hosts (ADR-0168 §3, `config:write`): `PATCH $APP_URL/environments/{env}`
`{"dns": {"provider": "<name or id>", "zone": "example.com"}}` binds an environment to a DNS
provider of the tenant (`"dns": null` removes it; `409 dns_in_manifest` while `opngw.yaml`
declares it; `422 dns_target_missing` without `[hosting] dns_target`/`dns_addresses`). After
each successful deployment its single view carries `dns: {state, records: [{name, type, action,
detail}]}`; provider errors never fail the deployment. `POST $APP_URL/deployments/{id}/dns-sync`
retries synchronously and answers that status (`409 not_live`, `409 no_dns_binding`). Audit:
`application.dns_binding.set|delete`, `dns.record.write|delete`.

Email sending (ADR-0108; `503` without `[email]`): add a domain as a zone plus an optional
subdomain (`{"zone": "example.com", "subdomain": "mail"}`; empty subdomain = the zone itself, next
to its current mail provider), publish the records of its DNS plan (DKIM, return-path SPF; DMARC
only where none applies; never anything at the apex), verify, then create a sending key bound to
From addresses or domains and send with it. `existing` lists the zone's records of other providers
(Microsoft 365, Google Workspace, Cloudflare, …): they stay as they are, never suggest changing them.

```sh
EMAIL_URL="$OPNGW_URL/api/tenants/$TENANT/email"
jq -n '{zone: "example.com"}' | curl -sf -X POST "$EMAIL_URL/domains?api-version=1" \
  -H "Authorization: Bearer $OPNGW_TOKEN" -H "Content-Type: application/json" -d @- | jq .records
curl -sf -X POST -H "Authorization: Bearer $OPNGW_TOKEN" "$EMAIL_URL/domains/example.com/verify?api-version=1" |
  jq '{status, records: [.records[] | {purpose, status, detail}]}'
jq -n '{name: "shop", allowed_from: ["noreply@example.com"]}' |
  curl -sf -X POST "$EMAIL_URL/keys?api-version=1" \
    -H "Authorization: Bearer $OPNGW_TOKEN" -H "Content-Type: application/json" -d @- | jq -r .secret
jq -n '{from: "Shop <noreply@example.com>", to: ["mara@customer.example"], subject: "Hi", text: "Hello"}' |
  curl -sf -X POST "$EMAIL_URL/messages?api-version=1" -H "Authorization: Bearer $OPNGW_MAIL_KEY" \
    -H "Idempotency-Key: welcome-42" -H "Content-Type: application/json" -d @-
```

A sending key (`opngw_mail_…`) reaches only `…/email/messages` of its tenant. A send answers `202`
with `status: queued`; poll `GET …/email/messages/{id}` (`queued`, `deferred`, `sent`, `failed`).
opngw delivers the mail itself (its own MTA, ADR-0123; nobody configures SMTP): per recipient,
`…/messages/{id}/events` shows `delivered` (the recipient's server took it) or `bounced`, and
bounces suppress the address (`hard_bounce`, `soft_bounce` for 24 hours, with `expires_at`).
A record reported as `conflict` (another SPF record at the return path) needs a person's decision;
never replace it on your own.

Email routing (ADR-0111; `503` without `[email.routing]`): receive mail at a verified sending
domain. `PUT $EMAIL_URL/routing/domains/example.com {"enabled": true}` returns the MX records
(`routing_mx`). When another provider already receives the domain's mail, that answers
`409 foreign_mx`: receive at a subdomain instead (`{"enabled": true, "subdomain": "in"}`, rules at
`…@in.example.com`); `takeover_apex: true` replaces the current provider, so ask before using it. `POST …/routing/destinations {"address"}` sends a verification mail; forwarding
starts only after a person confirms it. Rules: `POST …/routing/rules {"domain", "match": "address"
| "catch_all", "local_part", "action": "forward" | "drop" | "worker", "destinations": [...],
"worker": {application_id, environment, component}}` (subaddressing `user+tag@` → `user@` is on by
default). `GET …/routing/activity?outcome=` and `…/routing/metrics?days=` show what happened,
never contents.

Domain onboarding in one flow (ADR-0133, like `wrangler email sending enable`): `POST
$EMAIL_URL/onboarding {"name": "example.com", "purpose": "sending" | "routing" | "both", "dns":
"auto" | "manual", "provider_id"?, "routing_subdomain"?, "verify"?}` adds the domain, creates its
records through the tenant's DNS provider (`auto`: only new names, never another provider's) or
returns them in `records` for manual entry; `POST …/onboarding/example.com/verify` verifies once for
sending and routing and turns routing on. The answer has `status` (`pending`, `action_required`,
`active`), `steps` with a `code` each and `next`; repeat the same request safely. A `foreign_mx`
step means Microsoft 365/Exchange receives the apex: use `routing_subdomain`, do not take it over.
CLI: `opngw email domains enable example.com --purpose both --dns auto`.

DNS records through the tenant's DNS provider (ADR-0115; Cloudflare, Technitium or Hetzner): A, AAAA,
CNAME, TXT, MX (`10 mail.example.com`), SRV (`10 5 5060 sip.example.com` at `_sip._tcp.<domain>`),
CAA (`0 issue "letsencrypt.org"`) and NS, only at names the tenant owns (route or application
hosts, names under its verified domains or its organization's; `403 dns_name_not_owned` otherwise,
`422 dns_zone_not_found` outside the provider's zones). Preview first, then create; opngw changes
and deletes only records it created:

```sh
DNS_URL="$OPNGW_URL/api/tenants/$TENANT/dns-providers/$PROVIDER/records"
jq -n '{name: "example.com", kind: "MX", content: "10 mail.example.com"}' |
  curl -sf -X POST "$DNS_URL/preview?api-version=1" -H "Authorization: Bearer $OPNGW_TOKEN" \
    -H "Content-Type: application/json" -d @- | jq .action   # create | exists | conflict
jq -n '{name: "example.com", kind: "MX", content: "10 mail.example.com"}' |
  curl -sf -X POST "$DNS_URL?api-version=1" -H "Authorization: Bearer $OPNGW_TOKEN" \
    -H "Content-Type: application/json" -d @- | jq '{id, purpose}'
curl -sf -H "Authorization: Bearer $OPNGW_TOKEN" "$OPNGW_URL/api/tenants/$TENANT/managed-dns-records?api-version=1"
```

Change a value with `PUT …/managed-dns-records/{id}` (same name and kind), remove it with
`DELETE`. Domain verification records (`_opngw-verification.<host>` of user directory,
organization and bucket custom domains) need no manual step when a provider of the tenant serves
the zone: opngw publishes them itself (`purpose: verification:…`) and verifies the domain once the
record resolves; `…/verify` stays available. Installations may trust lab suffixes (`[domains]
trusted_suffixes`), where domains count as verified at once.

TURN for WebRTC (ADR-0154, like Cloudflare's TURN service): create a key once, then let the
backend fetch short-lived ICE servers per client with the key's token (never ship the token to
clients):

```sh
KEY=$(jq -n '{name: "calls"}' | curl -sf -X POST "$OPNGW_URL/api/tenants/$TENANT/realtime/turn/keys?api-version=1" \
  -H "Authorization: Bearer $OPNGW_TOKEN" -H "Content-Type: application/json" -d @-)
TURN_KEY_ID=$(jq -r .uid <<<"$KEY"); TURN_KEY_TOKEN=$(jq -r .key <<<"$KEY")   # token shown once
curl -sf -X POST "$OPNGW_URL/realtime/v1/turn/keys/$TURN_KEY_ID/credentials/generate-ice-servers" \
  -H "Authorization: Bearer $TURN_KEY_TOKEN" -H "Content-Type: application/json" -d '{"ttl": 86400}' | jq .iceServers
```

`/realtime/v1` replaces `https://rtc.live.cloudflare.com/v1` (same paths and answers; `…/credentials/
generate` is the older single-object form, `…/credentials/{username}/revoke` ends one early). `ttl`
is 1–172800 s. Usage per key and day: `GET …/realtime/usage?days=30`. A 503 `turn_not_configured`
means the operator has not set `[realtime.turn] hosts`.

Calls and meetings (ADR-0155/0156): a realtime app's secret authenticates Cloudflare Realtime
SFU's API under `$OPNGW_URL/realtime/v1/apps/$APP/sessions/…` (`new`, `{id}/tracks/new`,
`{id}/renegotiate`, `{id}/tracks/close`, `{id}/tracks/update`, `GET {id}`, and
`{id}/datachannels/new` with `{dataChannels: [{location: "local"|"remote", sessionId?,
dataChannelName}]}` → `id` for `createDataChannel(name, {negotiated: true, id})`; the offer needs a
data channel of its own); meetings, presets and
participants live under `…/api/tenants/$TENANT/realtime/kit/$APP/` (`meetings`,
`meetings/{id}/participants` → `{token}`, `presets`); participants join with
`wss://<api>/realtime/v1/kit/join?token=…` (the client kits do this). Open sessions:
`GET …/realtime/sessions`. `503 no_media_node` means no media node is connected
(`opngw-agent media` with a `media` setup key).

Analytics Engine (ADR-0140): datasets written with `writeDataPoint` are tables of Cloudflare's SQL
API, the SQL as the plain-text body, answers in ClickHouse's `FORMAT JSON` (default; `UInt64` such
as `count()` quoted), `JSONEachRow` or `TabSeparated`, errors as plain text (`422` with the
position). Needs `config:read`. List datasets with `GET …/analytics_engine/datasets`.

```sh
curl -sf "$OPNGW_URL/client/v4/accounts/$TENANT/analytics_engine/sql" -H "Authorization: Bearer $OPNGW_TOKEN" \
  --data "SELECT blob1 AS path, count() AS n FROM page_views WHERE timestamp > now() - INTERVAL '1' DAY GROUP BY path ORDER BY n DESC LIMIT 10"
```

Supported: SELECT/WHERE/GROUP BY/HAVING/ORDER BY/LIMIT/OFFSET/FORMAT, `SHOW TABLES`, the columns
`timestamp`, `index1`, `blob1…20`, `double1…20`, `_sample_interval` (always 1), `count`, `sum`,
`avg`, `min`, `max`, `countIf`, `sumIf`, `avgIf`, `argMax`, `argMin`, `quantileExactWeighted`,
`toStartOfInterval`, `toStartOf*`, `intDiv`, `now()`, UTC only; no joins or subqueries.

Enterprise SSO of a directory organization (ADR-0109): save the connection (SAML metadata or OIDC
issuer), claim and verify the customer's domain, test, then switch it on; or hand the customer's IT
a setup link instead:

```sh
SSO_URL="$OPNGW_URL/api/tenants/$TENANT/realms/$REALM/organizations/$ORG/sso"
jq -n --rawfile xml idp-metadata.xml '{name: "Contoso", config: {protocol: "saml"},
    saml_metadata: $xml, jit: true, default_roles: ["member"]}' |
  curl -sf -X PUT "$SSO_URL?api-version=1" \
    -H "Authorization: Bearer $OPNGW_TOKEN" -H "Content-Type: application/json" -d @- | jq .service
jq -n '{domain: "contoso.com"}' | curl -sf -X POST "$SSO_URL/domains?api-version=1" \
  -H "Authorization: Bearer $OPNGW_TOKEN" -H "Content-Type: application/json" -d @- |
  jq '{record_name, record_value}'
curl -sf -X POST -H "Authorization: Bearer $OPNGW_TOKEN" "$SSO_URL/domains/contoso.com/verify?api-version=1"
curl -sf -X POST -H "Authorization: Bearer $OPNGW_TOKEN" "$SSO_URL/test?api-version=1" | jq -r .link
jq -n '{hours: 72}' | curl -sf -X POST "$SSO_URL/setup-links?api-version=1" \
  -H "Authorization: Bearer $OPNGW_TOKEN" -H "Content-Type: application/json" -d @- | jq -r .link
```

Open the test link in a browser; the outcome is `connection.last_test` of `GET $SSO_URL`. Switch
the connection on with `enabled: true` in the next `PUT` (send the whole connection again; fields
left out keep their value). `enforcement: "sso_only"` refuses every other sign-in for the verified
domains — ask a person first. SCIM tokens (`POST $SSO_URL/scim-tokens`, `opngw_dscim_…`) reach only
`/scim/v2/directory/{org}` of that organization.

## Rules

- Show what a call will change and get agreement before deploying, rolling back, revoking or deleting,
  unless the user asked for exactly that.
- Do not print tokens or keys; pass them through the environment, and pipe new secrets into the
  secret store.
- Make scripts repeatable: list first, create only what is missing.
