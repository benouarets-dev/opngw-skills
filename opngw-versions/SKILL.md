---
name: opngw-versions
description: "Run several versions of an API side by side in opngw, make a new version stable, deprecate old ones with Deprecation and Sunset headers, see who still calls them and retire them. Use when releasing a breaking API change or planning the end of an API version."
license: AGPL-3.0-only (text), MIT (code examples and starters)
metadata:
  version: "0.1.13"
---

# API versions

| Status | Reachable | Response headers |
|---|---|---|
| `draft` | Not deployed | |
| `beta` | When selected | `Api-Version` |
| `stable` | When selected, and on the default path (at most one per API) | `Api-Version` |
| `deprecated` | When selected | `Api-Version`, `Deprecation`, `Sunset`, `Link` |
| `retired` | No: `410`, `{"error":"version_retired"}` | |

Clients select a version with the path (`/v2/orders`, the segment is removed before the application
sees it) or the header `Api-Version: 2`. Without a selection the stable version answers. Clients in
production should select one.

## Start with a version

Give the first release version `1`, so a second one needs no migration:

```yaml
format: 1
pools:
  - { name: orders-v1, targets: ["10.0.0.5:8080"] }
  - { name: orders-v2, targets: ["10.0.0.6:8080"] }
apis:
  - name: Orders
    versions:
      - name: 1
        status: deprecated
        sunset_at: 2027-06-30T00:00:00Z
        link: https://docs.example.com/orders-v2
      - name: 2
        status: stable
routes:
  - { api: Orders, version: 1, prefix: /orders, pool: orders-v1, access: { api_key: { scopes: ["orders:read"] } } }
  - { api: Orders, version: 2, prefix: /orders, pool: orders-v2, access: { api_key: { scopes: ["orders:read"] } } }
```

The same pool can serve both. Each pool has its own id, so an application checking the identity
header expects the audience of its own pool.

## Release a breaking change

1. Version `2` as `beta`, with routes; deploy and test under `/v2/…`.
2. `2` → `stable`, `1` → `deprecated`; deploy. The default path now serves version 2.
3. Set `sunset_at` and `link` on version 1 and tell the callers.
4. Watch who still calls it (token with `config:read`):

   ```sh
   curl -s -H "Authorization: Bearer $OPNGW_TOKEN" "$OPNGW_URL/api/v1/tenants/$TENANT/apis/$API/usage?days=30"
   ```

5. At the sunset gateways answer `410` on their own, without a deployment. Then set `retired` and
   remove the routes. Moving `sunset_at` and deploying brings the version back.

Firewall rules and WAF exceptions hold for all versions; `api.version` in a rule limits it to one
(`opngw-protection`).

Adding fields or endpoints is not a breaking change and needs no new version.

## Import

`POST /api/v1/tenants/{tenant}/apis/import` turns an OpenAPI document into API, version, route and
request validation in one step; `"dry_run": true` shows the result first (`opngw-api`).
