---
name: opngw-certificates
description: "Certificates in opngw: public TLS certificates for hosts (ACME HTTP-01, TLS-ALPN-01, DNS-01), mTLS between gateway and targets, the internal ACME server for targets, and checking or revoking certificates. Use when setting up HTTPS for a host, securing the connection to a target, or debugging TLS."
license: AGPL-3.0-only (text), MIT (code examples and starters)
metadata:
  version: "0.1.14"
---

# Certificates

| Connection | Certificate | How |
|---|---|---|
| Client → gateway | Public (Let's Encrypt or another ACME CA) | Requested per tenant, renewed automatically |
| Edge ↔ gateway, node ↔ control plane | Node identity | Automatic |
| Gateway → target | mTLS from the opngw CA | `tls: true` on the pool |

## Public certificate

Needs `[acme]` in the control plane, a deployed route with the host, and DNS pointing at the
gateways. The host must be the host of one of the tenant's routes.

```sh
curl -s -X POST "$OPNGW_URL/api/v1/tenants/$TENANT/public-certificates" \
  -H "Authorization: Bearer $OPNGW_TOKEN" -H "Content-Type: application/json" \
  -d '{"hosts": ["api.example.com"]}'
```

| `challenge` | Needs | Wildcards |
|---|---|---|
| `http-01` (default) | Port 80: `listener.http_address` on the gateways | no |
| `tls-alpn-01` | Port 443 | no |
| `dns-01` | `dns_provider_id` of a DNS provider of the tenant | yes |

It is `pending`, then `valid`. `last_error` names a failure; the next attempt follows after 15
minutes. Test against the CA's staging directory first, production limits are strict.

Hosted applications (`opngw-app`) need no request: opngw obtains certificates for every route host
of a live application, HTTP-01 for a host and DNS-01 through the tenant's DNS provider for a
wildcard such as `*.example.com`.

## mTLS to targets

```yaml
format: 1
pools:
  - name: orders
    targets: ["orders.internal:8443"]
    tls: true
```

The gateway then uses TLS 1.3, verifies the target against the opngw root and presents its own client
certificate. The target needs:

1. A server certificate for exactly the name in `targets`, from the internal ACME server or
   `POST /api/v1/tenants/{tenant}/certificates` (`profile: server`).
2. The opngw root as trust anchor for client certificates, **required**, so only gateways connect.

Internal ACME, renewing on its own: create a binding key in the console (Certificates → Internal ACME
server), then on the target:

```text
certbot certonly --standalone \
  --server https://control.example.com/acme/<tenant>/directory \
  --eab-kid <key id> --eab-hmac-key <hmac key> -d orders.internal
```

Only names that are targets of the tenant's pools are issued. Certificates last 30 days; keep the
renewal timer running and reload the server after renewal.

mTLS proves that a gateway connects. It does not replace verifying the identity header
(`opngw-identity`).

## Hosted components (opngw.yaml)

Every container component has an identity in `/etc/opngw-identity` (ADR-0162), renewed by the
runner; nothing to issue by hand.

- `mtls: optional | required` on a component: it serves TLS with that identity through the SDK's
  server helper (`mtlsServerOptions()` / `MTLSServerConfig()` / `mtls_server_context()` …).
  Client certificates are accepted from components and the gateways only; `peerCaller` names the
  caller. Siblings get `"tls": true` and `https://` in `OPNGW_COMPONENTS` and call with the client
  helper (`mtlsAgent("pay")` / `MTLSHTTPClient("pay")` …). Routes, readiness checks and service
  bindings keep working: gateways and the runner speak TLS and check the component's name.
- `acme: true`: for software with its own ACME client (Caddy, Traefik, certbot). Only that
  component gets `OPNGW_ACME_DIRECTORY`, `OPNGW_ACME_EAB_KID` and the secret
  `OPNGW_ACME_EAB_HMAC`, a key of its environment (previews have their own). Orders may name only
  `<component>.<environment>.<application>.internal` of that environment. Rotate with
  `POST …/applications/{id}/environments/{env}/acme-key/rotate` (`{"restart": true}` to deploy at
  once; the old key works 24 h more), revoke with `DELETE …/acme-key`. The key is never shown.
- Both need a container with a port (not isolates, workflows or workers with `replicas: 0`).

## Check

```sh
openssl s_client -connect api.example.com:443 -servername api.example.com </dev/null 2>/dev/null |
  openssl x509 -noout -subject -issuer -enddate -ext subjectAltName
```

| Symptom | Cause |
|---|---|
| Self-signed certificate for a host | No valid public certificate yet; look at `last_error` |
| `503` `no_healthy_target` after `tls: true` | The target has no certificate for its name, or does not trust the root |
| Issuing rejected | The host is not the host of a route, or the name is not a target |

Revoke with `POST /api/v1/tenants/{tenant}/certificates/{serial}/revoke`; the CRL and OCSP show it.
Never turn off certificate verification to get past an error.
