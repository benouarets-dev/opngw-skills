---
name: opngw-operations
description: "Operate and debug applications behind opngw: gateway error codes, traffic log, security events, metrics, audit log and offline verification, log export to webhooks, syslog and OpenTelemetry, hosted application logs, database backups and restore, tenant export and import, retention and data subject requests. Use when a request fails, for monitoring, log shipping, restoring data, moving a tenant or compliance evidence."
license: AGPL-3.0-only (text), MIT (code examples and starters)
metadata:
  version: "0.1.14"
---

# Operate and debug

## Is it the gateway or the application?

Every answer carries `X-Request-Id`. A gateway answer is
`{"error": "<code>", "request_id": "<id>"}` with one of these codes:

| Status | Code | Meaning | Look at |
|---|---|---|---|
| 400 | `bad_request` | Malformed request, or rejected by the OpenAPI document | Security events |
| 401 | `unauthorized` | Missing or invalid credential | `opngw-auth` |
| 403 | `insufficient_scope` | A scope is missing | `opngw-auth` |
| 403 | `insufficient_permission` | The person lacks a permission (roles of the user directory) | `opngw-auth` |
| 403 | `organization_required` | The token is for no organization | `opngw-auth` |
| 403 | `blocked` | Firewall rule or WAF (the status can differ per rule) | Security events |
| 403 | `challenge_required` | A `challenge` rule, client without clearance | Rules |
| 403 | `tls_version_too_low` | Public bucket domain with `min_tls: 1.3`, client without TLS 1.3 | Bucket domain |
| 404 | `no_route` | Host and path match no deployed route | Deployment, host, prefix |
| 404 | `not_found` | `/` of a public bucket (listings are never public) | ADR-0127 |
| 405 | `method_not_allowed` | Public buckets serve only `GET` and `HEAD` (`Allow` header) | ADR-0127 |
| 410 | `version_retired` | API version retired or past its sunset | `opngw-versions` |
| 413 | `payload_too_large` | Above `max_body_bytes` | Route |
| 421 | `wrong_region` | Tenant pinned to another data region | DNS, edges |
| 429 | `rate_limited` | Rate limit or quota | `Retry-After` |
| 502 | `bad_gateway` | Target closed or sent an invalid answer | Application log |
| 503 | `no_healthy_target` | All targets unhealthy or their circuit is open, or an isolate host is starting again (`Retry-After: 2`, at most 60 s) | Health check; retry after the header |
| 503 | `isolate_host_busy` | The isolate host of the route's isolate already has 256 requests in flight (over all isolates it runs; `Retry-After: 1`) | Retry after the header; spread slow requests |
| 504 | `gateway_timeout` | No response head within `timeout_ms` | Application, `timeout_ms` |

Other codes come from the application. gRPC callers get the matching `grpc-status`.

## Find one request

```sh
curl -s -H "Authorization: Bearer $OPNGW_TOKEN" \
  "$OPNGW_URL/api/v1/tenants/$TENANT/traffic?request_id=$REQUEST_ID"
```

Filters: `status` (`404`, `5xx`), `route`, `credential`, `limit`, paging with `before` and
`before_at`. Log the same id in the application. The traffic log holds no bodies, queries or full
client addresses.

## No route or no healthy target

1. Deployed? The draft alone is not live: `opngw config apply -f opngw.yaml --dry-run` shows
   differences, the console shows the rollout per node.
2. Host: a route with `host` does not answer on an IP address or another name.
3. Prefix: whole segments, without `/v2`.
4. Target: reachable **from the gateway** (in containers not `127.0.0.1`), health check path answers
   `200`, not protected by the application's own authentication.
5. A target returns after `healthy_threshold` successes and `probation_ms`.

## Metrics

- Tenant: console → Live, or `GET /api/v1/tenants/{tenant}/live?window=60`; it lags 2–4 seconds.
- Operator: Prometheus at `/metrics` on each gateway's admin address, with `/healthz` and `/readyz`.
  Keep that address internal.

## Security events

`GET /api/v1/tenants/{tenant}/security-events` lists what rules, WAF, spam and request validation
found, also in `monitor` mode. Read it before switching to `block`.

## Audit

Every change is recorded in a hash chain with signed checkpoints. Evidence without a server:

```sh
opngw audit export -o audit.jsonl
opngw audit verify -f audit.jsonl --public-key "$OPNGW_AUDIT_KEY"
```

Export needs `audit:read`. Give `verify` the control plane's public key from a trusted place;
without it the key inside the file is used, which proves consistency but not the origin.

## Ship logs

Console → Manage → Log export (tenant admins).

| Kind | Endpoint | Format |
|---|---|---|
| Webhook | `https://…` | JSON batches, HMAC signature |
| Syslog | `tls://host:6514` | RFC 5424 over TLS |
| OTLP | `https://host:4318/v1/logs` | OTLP/HTTP, JSON |

Delivery is at least once: deduplicate by `id` (traffic, security events) or `seq` (audit). Verify
webhooks over the raw body, in constant time, and reject old timestamps:

```js
import crypto from "node:crypto"

export function verify(secret, header, rawBody) {
  const match = /^t=(\d+),v1=([0-9a-f]{64})$/.exec(header ?? "")
  if (!match || Math.abs(Date.now() / 1000 - Number(match[1])) > 300) return false
  const expected = crypto.createHmac("sha256", secret).update(`${match[1]}.`).update(rawBody).digest()
  return crypto.timingSafeEqual(expected, Buffer.from(match[2], "hex"))
}
```

## Hosted applications

- Runtime logs of a component: console (application → Logs) or `GET …/applications/{id}/logs`
  (`config:deploy`); read from the runner on request, not stored.
- Databases are backed up continuously into the object storage and kept seven days. Restore to a
  point in time in the console or with `POST /api/v1/tenants/{tenant}/databases/{id}/restore`
  (SQLite) or `POST /api/v1/tenants/{tenant}/applications/{id}/postgres/{environment}/{resource}/restore`
  (PostgreSQL), body `{"at": "<RFC 3339>"}`. Every change after that time is lost; ask first.
- PostgreSQL export and import (console → Databases): `GET /api/v1/tenants/{tenant}/postgres` lists
  the instances (`id`, application, environment, resource, backups, last export and import).
  `POST …/postgres/{instance}/exports` queues a `pg_dump -Fc` on the instance's runner without
  interrupting it; poll `GET …/postgres/{instance}/jobs/{job}` until `succeeded` or `failed`, then
  `GET …/exports/{job}/download` within seven days. `POST …/postgres/{instance}/imports?confirm=<resource>`
  with the dump as raw body (custom format or plain SQL, at most 10 GiB) REPLACES the database:
  restored as the owner role into a new database that takes over only if the restore succeeded
  (plain SQL: dump with `--no-owner --no-acl`). The state before stays reachable through a
  point-in-time restore. One job per instance at a time; `config:deploy`; audited.
- Standalone PostgreSQL (console → Databases, ADR-0081, ADR-0083): `POST
  /api/v1/tenants/{tenant}/postgres` `{"name", "version"?, "grants"?, "owner"?}` (`config:write`)
  places a database on a runner. It has no public address: applications bind it with
  `resources.db: { kind: postgres, database: <name> }`, people use the database editor.
  `POST …/postgres/{instance}/connection` (`config:deploy`, audited) shows database, roles and
  passwords; `POST …/{instance}/restore` `{"at"}`, `DELETE …/{instance}` `{"confirm": "<name>"}`
  (`409 in_use` while an environment binds it). The instance view lists the binding
  environments under `bindings`.
- Data services are reached only inside the installation (ADR-0083): buckets, SQLite databases
  and standalone PostgreSQL through bindings (`http://<resource>`, `postgres://…@<resource>:5432`
  in the environment's network) once `[hosting.bindings]` is set; without it buckets and SQLite
  keep the public endpoints.
- Bucket writes beyond `[hosting] storage_quota_bytes` answer `403 QuotaExceeded`.
- Bucket replication (ADR-0139): `GET /api/v1/storage/replication` (platform) lists every bucket's
  replicas with `status` `replicated`, `degraded` (fewer than `[storage] replication_factor`, one
  filling or behind), `unavailable` (no primary serves) or `unplaced` (no storage node started with
  `--advertise-url`). A silent primary is replaced after `failover_after_secs`, a silent replica
  after `replace_after_secs`; a node that comes back repairs on its own. Writes answering
  `503 ServiceUnavailable` did not reach a majority of replicas.
- Each replica also shows `stored_bytes` (bytes on that node; copies inside a bucket share
  content-addressed chunks, ADR-0161), `scrub_repaired` (damaged or missing chunks fetched again
  from another replica) and `scrub_failed` (chunks no replica could supply: investigate the disk).
- Realtime database changes (ADR-0170): sockets closed with 4000 (no heartbeat 60 s), 4001
  (kicked), 4003 (public key rotated: new key), 4008 (slow consumer), 4009 (no join in 10 s);
  `system checks_behind` means checks lag > 10 s (busy table × many identities), `refetch` a lost
  cursor; a missed check never leaks a row. `GET …/realtime/changes/connections`, kick, revoke
  tokens, limits: [realtime-changes.md](../opngw-app/references/realtime-changes.md).

## Move a tenant

Console → Settings → Tenants: export a tenant into one archive, encrypted with a passphrase of at
least 12 characters (Argon2id, AES-256-GCM), and import it into an organization of another
installation (or the same one after the tenant was removed; the tenant keeps its id). The archive
holds configuration, applications with secrets and variables, user directories with their people,
certificates and keys, and, with object storage, bucket objects and database backups.
Organization owners and admins only; the endpoints `POST /api/v1/tenants/{tenant}/export`
(`{"passphrase"}`) and `POST /api/v1/organizations/{org}/tenants/import` (archive as body,
passphrase percent-encoded in `x-transfer-passphrase`) need the console session (cookie
`__Host-opngw_session` and the console's `Origin`); management tokens are refused. Deploy the
applications again after an import.

## Create an organization

Platform admins create organizations in the platform console. Where the installation allows it
(`[organizations] self_service = true` in `control.toml`, ADR-0165), a signed-in person creates one
with `opngw org create "<name>" [--slug <slug>] [--json]` or `POST /api/v1/organizations`
(`{"name", "slug"}`) and becomes its owner. Management tokens are refused (403). `403
self_service_disabled`: self-service is off, ask a platform admin; `403 organization_limit`: the
person owns `max_per_user` organizations already; `409`: the slug is taken.

## Delete an organization

Owners (tenant console: Settings → Danger zone; `opngw org delete <org> [--cascade] [--yes]`) and
platform admins (platform console: the organization's page) only; management tokens are refused.
`GET /api/v1/organizations/{org}/deletion` lists what keeps it (`blockers`: `[{kind, count}]` of
applications, postgres, databases, buckets, pipelines, pipeline_sinks, pipeline_streams,
iceberg_catalogs, storage_keys, managed_dns_records, registry_repositories, github_installations,
domains). `DELETE /api/v1/organizations/{org}` with
`{"confirm": "<slug>", "cascade": false}`: `400 confirmation_mismatch` for another slug,
`409 organization_not_empty` (blockers in `diagnostics.blockers`) while resources exist. With
`"cascade": true` they are deleted through their own paths (workloads first, then data, DNS
records at the provider, registry manifests, GitHub installations, verified domains); a failure
leaves the rest, and the same request again continues. Tenants, members, invitations and tokens go
with the organization; users and the audit log stay (`organization.delete`, ADR-0164). Read-only
organizations (unpaid, `402`) are deleted by a platform admin. Deleting is final: ask the person to
confirm before you cascade.
- Platform admins delete a tenant or an organization now or on a date (ADR-0164 addendum):
  `POST /api/v1/platform/deletions` with `tenant_id` or `organization_id`. Use `at` (RFC 3339, at
  least one hour ahead) and `suspend` (default true) to schedule, or `now: true`, `confirm` (the
  tenant's name or the org's slug) and `mfa_challenge` to delete at once. Deleting at once
  (including `DELETE /organizations/{org}` on the platform surface) first answers
  `428 mfa_confirmation_required`: `diagnostics.step_up.number` must be approved in the opngw app,
  then send the request again with the challenge id.
  - `GET …/platform/deletions/preview` tells whether the organization stays without its last
    tenant. `GET`/`DELETE /platform/deletions[/{id}]` list and cancel (`409 deletion_running`).
  - Owners are e-mailed when it is scheduled and 24 h before.
  - A suspended tenant answers `423 scheduled_for_deletion`: its routes and workloads are off, its
    data is kept. Members read `GET /tenants/{tenant}/deletion` for the date.
  - A denied app confirmation answers `403 mfa_denied`, an expired one `410 mfa_expired`; while
    it is pending, the same request returns the same challenge.
  - From the command line (ADR-0089 addendum): `opngw login --platform --server <platform
    console>`; the admin types the code on the platform console's `/device` page and approves in
    the app. Then `opngw platform tenant delete <org>/<tenant> --at +2d` (or RFC 3339,
    `--no-suspend`), `--cancel`, or `--now` (waits for the app; in scripts
    `--confirm-name <tenant name> --yes`), and `opngw platform deletions`. The platform login
    (`opngw_pt_`) ends after an hour without use, eight hours at most, or with the admin role;
    management tokens and `OPNGW_TOKEN` have no platform access.

## Usage and billing

- Usage of the current period (UTC month), tenant and organization, with daily series:
  `GET /api/v1/tenants/{tenant}/billing`; totals per period: `…/billing/usage?months=6`. Requests and
  bandwidth (response bytes out) come from the gateways' usage reports.
- With billing on (platform console → Billing), the same view carries plan, quotas, dunning `state`
  and `payment_method_ready`. `402 billing_read_only` on a change means the organization has an
  overdue invoice (read-only or suspended; suspended tenants are not served by the gateways, nothing
  is deleted); `402 plan_limit` on `POST …/routes` means the plan's route limit. Pay or add a payment
  method in the console (Settings → Usage & billing); invoices:
  `GET /api/v1/organizations/{org}/billing/invoices`. Never ask for card data: payment methods are
  only entered on Stripe's or Mollie's hosted pages.

## Data protection

- Retention per tenant (`GET /api/v1/tenants/{tenant}/retention`): traffic 14 days, security events
  90, usage 90 by default. Shortening it deletes data at the next hourly run and needs a tenant admin.
- A tenant archive contains people, password hashes, secrets and data: keep it and its passphrase
  like the secrets themselves.
- Erase the records of one caller:
  `DELETE /api/v1/tenants/{tenant}/credentials/{credential}/data`. It cannot be undone; ask first.
- A tenant pinned to a data region is served and logged only there. The region is set once and every
  route then needs a `host`. `x-opngw-partial: <n>` on log queries means `n` gateways did not answer.
