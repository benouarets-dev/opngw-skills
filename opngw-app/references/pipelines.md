# Pipelines as tables (ADR-0159)

Cloudflare Pipelines' current model on opngw: tenant objects, not manifest resources.

- **Stream**: receives records (`POST` a JSON array of objects to its `endpoint`).
- **Sink**: where files go: `type: r2` (a bucket of the tenant, JSON or Parquet files).
- **Pipeline**: `INSERT INTO <sink> SELECT … FROM <stream> [WHERE …]`.

Wrangler-shaped API (Cloudflare's envelope `{result, success, errors, messages}`, lists with
`result_info` and `page`/`per_page`, `name` filter), in both
`/api/v1/tenants/<tenant>/pipelines/v1/…` and `/client/v4/accounts/<tenant>/pipelines/v1/…`:

| Path | Methods |
|---|---|
| `streams`, `streams/<id or name>` | GET, POST; GET, PATCH (`http`, `worker_binding` only), DELETE |
| `sinks`, `sinks/<id or name>` | GET, POST; GET, DELETE |
| `pipelines`, `pipelines/<id or name>` | GET, POST; GET, DELETE |
| `validate_sql` | POST `{ "sql" }` → `{ "tables": { <name>: { id, version, type, name } } }` |

`config:read` reads, `config:write` changes (audited). A stream or sink a pipeline uses answers
`409` on DELETE: delete the pipeline first.

## Streams

```json
{ "name": "events",
  "schema": { "fields": [
    { "name": "id", "type": "int64", "required": true },
    { "name": "user", "type": "string" },
    { "name": "at", "type": "timestamp", "unit": "millisecond" } ] },
  "http": { "enabled": true, "authentication": true, "cors": { "origins": ["https://app.example"] } } }
```

- Names are SQL identifiers (`[A-Za-z_][A-Za-z0-9_]*`, ≤ 128).
- Types: `bool`, `int32`, `int64`, `uint32`, `uint64` (≤ 2^63−1), `float32`, `float64`,
  `decimal128` (`precision`, `scale`), `string`, `timestamp` (`unit`, default millisecond;
  RFC 3339 text or a number in the unit), `json`, `binary`/`bytes` (base64), `list` (`items`),
  `struct` (`fields`), each with `required`. No schema: unstructured, one `json` column `value`.
- `http` defaults: enabled, authentication on. Authenticated ingest needs a management token of
  the tenant with `pipelines:send` (or `config:write`), or a person with `config:write`.
- Ingest: ≤ 5 MiB per request; answer `{"result": {"committed": n}}`; **invalid records are
  accepted and dropped** (as Cloudflare). Records are staged in each reading pipeline's sink
  bucket (`__pipelines/<pipeline id>/incoming/`) before the answer; a stream no pipeline reads
  drops them.
- Not yet: Worker bindings to a stream (`pipelines: [{ binding, stream }]`; the `pipeline` form is
  the per-project queue of `references/workers.md`).

## Sinks

```json
{ "name": "lake", "type": "r2",
  "format": { "type": "parquet", "compression": "zstd" },
  "config": { "bucket": "lake", "path": "events",
              "partitioning": { "time_pattern": "year=%Y/month=%m/day=%d" },
              "rolling_policy": { "interval_seconds": 300, "file_size_bytes": 104857600 } } }
```

- `config.bucket` must be a bucket of the tenant; `credentials`, `token`, `account_id` are
  accepted and dropped (the control plane writes with the tenant's console key).
- Formats: `json` (`compression` `uncompressed`/`gzip`, `timestamp_format`
  `rfc3339`/`unix_millis`, `decimal_encoding`) or `parquet` (`uncompressed`, `snappy`, `gzip`,
  `lz4`; **`zstd` is written as snappy**, the file names its codec; `row_group_bytes`). Default:
  Parquet.
- Files: `<path>/<time_pattern>/<prefix><ms>-<id><suffix>.parquet|json|json.gz`; `%Y %m %d %H %M
  %S` in UTC of the batch's first record. A roll happens when the oldest staged record is
  `interval_seconds` old (default 300) or the staged bytes reach `file_size_bytes`; ≤ 64 MiB or
  1,000 staged requests per file. At least once.
- A sink `schema` checks each output row (rows that do not fit are dropped); without one, columns
  that are stream columns keep their type, computed ones take their first value's type.
- `type: r2_data_catalog` comes with the Iceberg catalog (ADR-0159 §5).

## Pipeline SQL

Runs on SQLite per batch over a table named after the stream (timestamps are integers in their
unit, `json`/`list`/`struct` JSON text, `binary` blobs, booleans 0/1). One read-only statement;
30 s; ≤ 5,000,000 output rows. DataFusion-only syntax of Cloudflare's pipelines is not translated.
A pipeline whose rolls fail 3 times in a row shows `status: "failed"` and `failure_reason`.
