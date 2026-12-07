---
name: opngw-config
description: "Write and deploy opngw.yaml, the declarative configuration of an opngw tenant (pools, APIs, routes, rules, lists, WAF), with opngw config export and apply. Use when creating or changing routes, pools or any gateway configuration, previewing changes, deploying, rolling back or setting up a pipeline."
license: AGPL-3.0-only (text), MIT (code examples and starters)
metadata:
  version: "0.1.14"
---

# Configuration with `opngw.yaml`

One YAML file describes a tenant. `opngw config apply` makes the tenant's draft match the file; a
deployment puts the draft live. All fields: [references/fields.md](references/fields.md).

## Sign-in and token

On their own machine people sign in through the browser, never with a token (guide
[The opngw CLI](https://developers.opngw.com/developers/cli)):

```sh
opngw login --server https://console.example.com   # confirm the code in the console
opngw whoami                                        # person, organization, tenant
opngw switch --tenant acme/staging                  # the tenant commands act on
opngw link                                          # bind an application's directory
```

Pipelines use a management token, which wins over the stored login. A person creates it in the
tenant console → Settings → API tokens (tenant, scopes, 1–365 days); it is shown once.

| Scope | Allows |
|---|---|
| `config:read` | Export, dry runs, pending changes; every command needs it |
| `config:write` | `apply`, API keys, directories |
| `config:deploy` | `apply --deploy`, rollback |
| `audit:read` | Audit log |
| `people:read`, `people:manage` | People and organizations of user directories (`opngw-auth`) |
| `registry:pull`, `registry:push` | `docker pull`/`push` in the organization's image registry (`opngw-app`) |
| `stream:read`, `stream:write` | Stream's videos, uploads, signing keys, watermarks and webhook only (`opngw-app` references/stream.md) |
| `pipelines:send` | Sending records to the tenant's pipeline streams over their HTTP ingest endpoint only (`opngw-app` references/pipelines.md) |

A token works for its tenant only, never beyond its owner's rights, and not for members or single
sign-on.

```sh
export OPNGW_URL=https://console.example.com # the console passes /api/v1 on
export OPNGW_TOKEN                           # from a secret store, never as an argument
export OPNGW_CA_FILE=ca.pem                  # only for a private CA
```

## Work flow

```sh
opngw config export -o opngw.yaml            # start from what is there
opngw config apply -f opngw.yaml --dry-run   # what would change; stores nothing
opngw config apply -f opngw.yaml             # update the draft
opngw config apply -f opngw.yaml --deploy    # update the draft and deploy it
```

1. Export first if the tenant is not empty. Writing a file from scratch would remove what the
   sections do not list.
2. Read the `removed` column of the dry run. An unexpected removal means a section is incomplete.
3. Deploy only with the user's agreement, then verify with a real request.

Errors name the place, for example `routes[1]: unknown pool "shopp" (HTTP 400)`. The whole file is
checked before anything is stored.

## Example

```yaml
format: 1
pools:
  - name: shop
    targets: ["10.0.0.11:8080", "10.0.0.12:8080"]
    health_check: { path: /healthz }
    circuit_breaker: { consecutive_failures: 5, open_ms: 30000 }
    slow_start_ms: 30000
apis:
  - name: Shop
    versions:
      - name: 1
        status: deprecated
        sunset_at: 2027-06-30T00:00:00Z
        link: https://docs.example.com/shop/migrate-to-v2
      - name: 2
        status: stable
routes:
  - api: Shop
    version: 1
    host: shop.example.com
    prefix: /shop
    pool: shop
    access: { api_key: { scopes: [] } }
  - api: Shop
    version: 2
    host: shop.example.com
    prefix: /shop
    pool: shop
    access:
      api_key: { scopes: ["shop:read"] }
      oauth: { directory: customers, scopes: ["shop:read"] }
    rate_limits: [{ key: credential, requests: 100, window_seconds: 60 }]
    quotas: [{ key: credential, requests: 100000, period: month }]
    max_body_bytes: 1048576
    timeout_ms: 5000
    retries: { attempts: 2, per_try_timeout_ms: 2000, on: [502, 503, 504] }
    rewrite: { prefix: /internal/shop, response_headers: { remove: [server] } }
    cors: { origins: ["https://app.example.com"], headers: [authorization], credentials: true }
lists:
  - name: office
    items: ["203.0.113.0/24"]
rules:
  - description: admin from the office only
    expression: http.path starts_with "/shop/admin" and not ip.src in $office
    action: { type: block, status: 403 }
waf:
  mode: block
  exceptions:
    - { rule: sqli, path_prefix: /shop/search }
```

`customers` is a directory of the tenant; directories and API keys are created in the console or
through the API (`opngw-auth`) and only named here.

## How sections and identity work

- **A section left out stays as it is. A section present replaces all objects of its kind**; an empty
  list removes them.
- Objects are matched by name (pools, APIs, lists), by host + prefix + version (routes) and by
  description (rules), and keep their ids. Renaming a pool therefore creates a new one with a new
  id, which changes the `aud` of the identity header.
- Rules run in file order. Give each a unique description.
- Version names may be written as numbers.
- The longest prefix wins and matches whole segments: `/auth` matches `/auth/x`, not `/authx`. Exact
  host beats wildcard beats no host.
- `strip_prefix: true` and `rewrite.prefix` exclude each other.
- OpenAPI documents: `schema: { mode: block, file: openapi/shop.yaml }`, the file next to
  `opngw.yaml`.

## Pool ids

Applications need the id of their pool (`OPNGW_POOL_ID`):

```sh
curl -s -H "Authorization: Bearer $OPNGW_TOKEN" "$OPNGW_URL/api/v1/token"                  # tenant id
curl -s -H "Authorization: Bearer $OPNGW_TOKEN" "$OPNGW_URL/api/v1/tenants/$TENANT/pools"
```

## Pipeline

```text
merge request:  opngw config apply -f opngw.yaml --dry-run     (token: config:read config:write)
main branch:    opngw config apply -f opngw.yaml --deploy      (token: + config:deploy)
```

Changes made in the console to a section the file contains are overwritten by the next apply.

## Undo

Deployments are numbered. Roll back in the console or with
`POST /api/v1/tenants/{tenant}/deployments/{revision}/rollback`, then bring `opngw.yaml` in line, or
the next apply undoes the rollback.
