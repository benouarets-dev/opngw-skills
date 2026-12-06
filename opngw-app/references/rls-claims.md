# Claims for row-level security (ADR-0129)

Every PostgreSQL instance opngw runs has schema `auth` (owned by the superuser, `USAGE` for the
owner and application roles), created at every start:

| Function | Returns |
|---|---|
| `auth.jwt()` | `jsonb` claims of the transaction (`request.jwt.claims`), `{}` without |
| `auth.uid()` | `text` claim `sub`, null without (not `uuid`: `key:<id>` subjects exist) |
| `auth.role()` | claim `role`, else `authenticated` with a `sub`, `anon` without |
| `auth.has_scope(text)` | whether the `scopes` array claim contains it |

Policies: `CREATE POLICY own ON notes USING (owner_id = (SELECT auth.uid()));` (the sub-select
evaluates once per statement). `uuid` columns: `owner_id::text = auth.uid()`. An existing
`auth.<fn>` owned by another role (Supabase migration) is kept.

Set the claims per transaction (local setting, safe with the bindings proxy's pool):

```ts
import { identityOf, identityClaims, claimsStatement } from "@opngw/sdk"
const identity = await identityOf(request, { keys, audience })
await client.query("BEGIN")
const { sql, params } = claimsStatement(identityClaims(identity))  // SELECT set_config('request.jwt.claims', $1, true)
await client.query(sql, params)
// … queries see only the caller's rows …
await client.query("COMMIT")
```

Go `ClaimsStatement(IdentityClaims(id))` (pgx), Python `claims_statement(identity_claims(id),
paramstyle="format")` (psycopg; `"numeric"` = `$1` for asyncpg), Rust
`claims_statement(&identity_claims(&id))` (sqlx), C# `Postgres.ClaimsStatement(Postgres.IdentityClaims(id))`
(Npgsql), Java `Postgres.claimsStatement(Postgres.identityClaims(id)).execute(conn)` (JDBC;
`claimsStatementNumbered` = `$1`). `CLAIMS_SETTING = "request.jwt.claims"`.
Claims: `sub`, `role: "authenticated"`, `auth_method`, `scopes`, `permissions`, and `iss`,
`tenant`, `organization`, `key_id`, `client_id` when present; no personal claims. Never build
claims from the unverified header. Without claims: `auth.uid()` null, `auth.role()` `anon`.
