# Database editor, structure, advisors and manual branches

Endpoints are below `/api/v1/tenants/{tenant}/…`; a leading `…` is `…/databases/{id}` (SQLite) or
`…/postgres/{instance}` (PostgreSQL, ids from `opngw db ls --postgres`).

## Browse and query (ADR-0083)

Console or API, audited, read-only unless `"write": true` (needs `config:deploy`):
`GET …/editor/schemas`, `…/editor/tables[?schema=]`, `…/editor/tables/{schema}/{table}` and
`…/rows?page=&per_page=`, `POST …/editor/query` with `{"sql", "write"}` (one statement; `403
read_only` for a write without `write`, `400 sql_error`). SQLite's schema is `main`. PostgreSQL
takes `"role": "app" | "owner"`; the statement runs in `BEGIN READ ONLY` and is rolled back unless
`write`; errors carry `sqlstate` and `position`; `409 not_running` while the instance is down.

## Structure and the table, relation and policy editor (ADR-0126 addendum)

`GET …/editor/schema?schema=&table=` (`opngw db schema <db> [--postgres] [--table t]`): tables and
views with `columns` (type, nullable, default, primary_key, identity, generated), `indexes`
(columns in order, `null` = expression, unique, primary, predicate, method, definition),
`foreign_keys` (name, columns, `references: {schema, table, columns}`, `on_delete`, `on_update`
as `no_action|restrict|cascade|set_null|set_default`), PostgreSQL `row_security: {enabled,
forced}`, `policies` (name, command, permissive, roles, using, with_check) and the instance's
`roles: {owner, app}`. The relation view is the foreign keys. SQLite keys have no name; at most
500 tables (`truncated`).

Changes answer `{sql, statements, dry_run, applied, duration_ms}`. Always show the SQL first:
`"dry_run": true` (body) or `?dry_run=true` (`DELETE`) runs nothing and needs only `config:read`;
applying needs `config:deploy`, runs as one transaction (PostgreSQL: owner role, several
statements as one `DO` block) and is audited (`database.schema`, `postgres.schema`).

| Change | API | CLI |
|---|---|---|
| Index (both) | `POST …/editor/indexes` `{table, columns, unique?, where?, method?, name?, schema?}` | `opngw db index create <db> --table t --columns a,b --unique --where 'x IS NOT NULL' --dry-run` |
| Rename index (PG) | `PATCH …/editor/indexes/{schema}/{name}` `{name}` | `opngw db index rename <instance> old new` |
| Drop index (both) | `DELETE …/editor/indexes/{schema}/{name}` | `opngw db index drop <db> name [--postgres]` |
| Foreign key (PG) | `POST …/editor/foreign-keys` `{table, columns, references: {table, columns?, schema?}, on_delete?, on_update?}`; `PATCH …/foreign-keys/{schema}/{table}/{name}` (drop + add); `DELETE` | `opngw db fk add <instance> --table posts --columns author_id --references users --on-delete cascade`, `opngw db fk alter …`, `opngw db fk drop <instance> posts posts_author_id_fkey` |
| Row level security (PG) | `PUT …/editor/tables/{schema}/{table}/row-security` `{enabled, forced?}` | `opngw db rls <instance> posts --enable --force` |
| Policy (PG) | `POST …/editor/policies` `{table, name, command?, permissive?, roles?, using?, with_check?}`; `PATCH …/policies/{schema}/{table}/{name}` `{name?, roles?, using?, with_check?}`; `DELETE` | `opngw db policy create <instance> --table posts --name own --command select --roles shop_app --using 'owner_id = (SELECT auth.uid())'` |

- Names are quoted; `where`/`using`/`with_check` are SQL in parentheses. `insert` policies take
  only `with_check`, `select`/`delete` only `using`; changing a policy's command needs a new
  policy. In the `PATCH`, `using`/`with_check` absent = unchanged, `null` = removed, a string =
  set; a removal answers `DROP POLICY` + `CREATE POLICY` (one transaction; `ALTER POLICY` cannot
  remove an expression), and a policy left without the expression its command needs is refused. Roles: names from `roles`, `public` (default), `current_user`, `session_user`.
- SQLite has no foreign key changes (rebuild the table in a migration) and no row level security.
- `400 invalid` (no statement can be made), `400 sql_error` with `sqlstate`, `403` without
  `config:deploy`.

## Advisors and query logs (ADR-0126 addendum)

`opngw db advisors <sqlite-db>` / `--postgres <instance>` (`GET …/advisors?category=&level=`):
`rls_disabled_in_public` (error: the app role reaches a table without RLS),
`policy_exists_rls_disabled`, `rls_enabled_no_policy`, `unindexed_foreign_keys`, `unused_index`,
`duplicate_index`, `no_primary_key` (SQLite: FK and duplicate indexes only). PostgreSQL
statements: `opngw db query-stats <instance> --order mean` (`pg_stat_statements`, live; `409
query_stats_unavailable` until the instance was redeployed) and `opngw db query-logs <instance>`
(5-minute windows with mean ≥ 100 ms, kept 7 days).

## Manual branches (ADR-0120 addendum)

Branch one database of an application environment without a preview:
`opngw db branch create <db> <name> [--postgres] [--mode schema|copy|empty]`, `opngw db branch
ls <db>`, `opngw db branch rm <db> <name>` (`GET|POST …/branches` `{name, mode?}`,
`DELETE …/branches/{name}`; `config:write` to create and remove).

- `schema` (default) copies tables and migration history, `copy` everything (PostgreSQL ≤ 5 GiB),
  `empty` nothing. `status`: `pending` → `copying` → `ready` | `failed` (`message`).
- SQLite: a new database, `database_id` (editor, tokens). PostgreSQL: a standalone database named
  `<name>` (`postgres_instance`, `postgres_database`; bind it with `{ kind: postgres, database:
  <name> }`), filled by export + import; the base's roles exist there for its policies.
- Names: 1–30 lowercase letters, digits, `-`. At most 10 previews and manual branches with
  branches per application (`422 branch_quota`); standalone databases and branches cannot be
  branched (`422 not_supported`): a SQLite database's `application` (`GET …/databases[/{id}]`)
  is `{id, environment, resource}` when it can be branched, `null` otherwise. Removing deletes the branch's database (`409 in_use` while a
  PostgreSQL branch is bound).

## Database regions (ADR-0125 addendum)

`GET …/databases/regions` (`opngw db regions`): regions of the database nodes with node counts,
`default_region` and `nodes_without_region` — what `read_replication.primary_region` and
`regions` may name (`GET /regions` lists gateway regions instead).
