# Pull request previews (ADR-0100)

With automatic deployment on and an environment `pull_requests: true`, every
pull request against the connected branch deploys its head (with the head's `opngw.yaml`) as
`<env>-pr-<n>`, served on `pr-<n>-<host>` for each route host (one wildcard DNS record covers
them; wildcard routes have no preview); closing or merging removes it, forks are never deployed.
A preview copies the base environment's asked secrets and variables; every resource of a preview
is its own (no resource kind blocks previews). List environments, previews, URLs and deployments with
`GET …/applications/{id}/environments`; remove one with `DELETE …/applications/{id}/previews/{n}`;
open one without GitHub with `PUT …/applications/{id}/previews/{n}` `{"branch", "base"?, "title"?,
"images"?}` (stored manifest, `config:deploy`).

## Database branches (ADR-0120)

Each `kind: sqlite` and `kind: postgres` (run by opngw, not
`database:`/external) resource of a preview is a branch of the database of the environment the
pull request's base branch deploys (usually production), made at the preview's first deployment;
the preview's deployment stays `pending` until its branches are ready, so its release step runs
the pull request's migrations on them. `branch: schema` (default: tables, indexes, views,
triggers plus the rows of migration history tables such as `_prisma_migrations`,
`__drizzle_migrations`, `d1_migrations`, `schema_migrations`; no other rows — production data is
personal data, GDPR Art. 25(2)), `branch: copy` (every row; SQLite copied on the database node,
needs agent 0.1.6; PostgreSQL `pg_dump`/`pg_restore`, at most 5 GiB) or `branch: empty`. Seed
test data in the release step. Timeouts: SQLite 10 min, PostgreSQL 60 min, then the deployment
fails with the reason (the next push retries). At most 10 previews with branches per app
(`422 branch_quota`). The environments view lists a preview's `databases`: resource, kind,
mode, status (`pending`/`copying`/`ready`/`failed`/`removing`), `source_environment`,
`branched_at`, message. Closing the preview deletes its SQLite branches (and KV/queues) and drops
PostgreSQL branches before the environment goes (then their backups).
