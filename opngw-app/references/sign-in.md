# Sign-in resources (ADR-0076)

`auth: { kind: oidc, directory: Shop, domain: id.shop.example, component: web, redirect:
/auth/callback, scopes: [shop:api], organizations: optional }` (all optional but `kind`; `domain`
lets opngw create the directory) gives `${auth-issuer}`, `${auth-client-id}`, `${auth-directory-id}`
and the secret `auth-client-secret`: opngw takes or creates the user directory and registers a web
client with the component's route hosts as redirect URIs at the first deployment; nothing is entered
by hand. Another directory or client is chosen in the application's settings.

`organizations` (`none`, `optional`, `required`) decides whether tokens carry the person's `org_id`;
an application that picks its tenant from it needs `optional` or `required`. Set, every deployment
keeps the client at it; left out, a new client gets `none`.

## Directory schema in the manifest (ADR-0076 addendum)

The roles, groups and custom profile fields an application needs in its user directory belong in
its manifest, on the `kind: oidc` resource. Every deployment applies them; nobody clicks them
together in the console, and the application's management token (ADR-0138,
[references/management-access.md](references/management-access.md)) only gives them to people.

### Declare

```text
resources:
  auth:
    kind: oidc
    directory: Shop
    organizations: required
    roles:
      - name: owner                        # as in tokens: a-z, 0-9, - and _ (1–50)
        description: Runs the company      # at most 200 characters
        permissions: [projects:write, billing:manage]
        manage_members: true               # organization roles only
      - { name: viewer, permissions: [projects:read] }
      - { name: support, kind: directory } # default kind: organization
    groups: [staff, beta-testers]          # slugs
    attributes:
      - { key: phone, label: Phone }       # kind: text (default), integer, boolean
      - { key: seats, label: Seats, kind: integer }
```

Limits as in the console: 100 roles, 100 groups, 32 attributes. Other resource kinds refuse the
keys. `opngw` (the CLI) validates them with the manifest.

### What a deployment does

- Missing entries are created and marked `managed_by: {application, resource}`; managed entries
  that differ are updated; managed entries the manifest dropped are deleted.
- Dropped (or retyped) entries that people still have stay and are reported (`in_use`): take them
  away (`PUT …/users/{user}/roles|groups|attributes`) and deploy again. Nothing cascades.
- Entries made in the console are taken over when identical, otherwise reported (`differs`).
  Entries another application's manifest defines are reported (`managed_elsewhere`).
- Reports are deployment warnings: `code: directory_schema`, `reason`, `directory`, `entries`
  (`role:<name>`, `group:<name>`, `attribute:<key>`), `message`. They come with the deployment
  and the environment and are replaced by the next deployment.
- Changes are audited under the application (`realm.role_create`, `realm.role_adopt`,
  `realm.group_delete`, `realm.attribute_save`, …).
- `branch: shared` previews leave the base directory's schema alone; previews with their own
  directory get it.

### API

- `GET …/realms/{realm}/roles` and `GET …/attributes`: each entry has `managed_by`
  (`{application, resource}` or `null`).
- `GET …/realms/{realm}/groups?details=true`: `[{name, managed_by}]` (without it: names).
- Changing or deleting a managed entry through the API or console answers
  `409 managed_by_manifest`: change the manifest instead.
