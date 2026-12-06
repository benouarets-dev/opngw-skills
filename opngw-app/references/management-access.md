# Management access of an application (ADR-0138)

An application's own token for the management API, limited to the people of one user directory.
Never ask the user for a personal token (`opngw_pat_…`) for this.

## Declare

```text
resources:
  auth: { kind: oidc, directory: Shop }
  mgmt: { kind: management_access, scopes: [people:read, people:manage], directory: auth }
```

`directory` names a `kind: oidc` resource of the manifest. The resource gives `${mgmt-url}` (the
management API's origin; paths start with `/api/v1`), `${mgmt-tenant-id}` and the secret `mgmt-token`
(`opngw_mgmt_…`); the realm is `${auth-directory-id}`. The token belongs to the environment, not a
person, and reaches only `users` (with their attribute values), `organizations`, `invitations`,
`groups` and `roles` of that directory, plus `GET …/attributes` (the list of its profile fields);
defining a profile field stays with a person. It never creates tokens or widens itself.

## Approval

The first deployment asking for new or wider scopes answers `422 approval_required`
(`diagnostics.approvals[]`: `grant`, `code`, `url`) and waits: a person of the tenant holding the
scopes allows it at `<console>/grants?code=…`, with `opngw grants approve <code>` or
`POST /api/v1/tenants/{t}/grants/{id}/approve`, and the deployment starts by itself (`opngw deploy`
prints link and code and follows it). Equal or narrower scopes need no approval; previews reuse the
base environment's approval with their own directory.

## Rotation and revocation

`opngw grants ls|approve|deny|rotate|revoke`. Rotation (also automatic at 90 days, at a deployment)
redeploys the environment and keeps the old token working for ten minutes. The token is revoked
with the resource, the environment or the application.
