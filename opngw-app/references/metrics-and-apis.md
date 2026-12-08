# Live logs, request metrics and API versions of an application

## Live logs and deployment events (ADR-0102)

`GET …/applications/{id}/logs/stream?environment=&component=` is a server-sent
event stream (`event: line` JSON `{component, replica, stream, time, text}`, last 100 lines
first, ends after 30 min or with `event: error`); `GET …/deployments/{d}/events` streams the
deployment view until it is finished; `GET …/applications/{id}/metrics?environment=&from=&step=`
gives containers per component, cold starts and request metrics (ADR-0158; `opngw app metrics`).

## Request metrics (ADR-0158)

The gateways count every request a routed component answers, per component and minute:
requests, `status_2xx` … `status_5xx` and the time to the response head in fixed latency buckets
(upper bounds 1, 2.5, 5, 10, 25, 50, 100, 250, 500 ms, 1, 2.5, 5, 10 s). The control plane adds up
all gateways and keeps minutes for 2 days and hours for 30 days. No path, client or credential is
counted. Requests the gateway answers itself after choosing the route (`413`, `429`, firewall
blocks, `502` when no container answers) count; requests that match no route do not.

```http
GET /api/v1/tenants/{tenant}/applications/{id}/metrics?environment=production&from=2026-12-06T00:00:00Z&step=15m&component=api
```

- `from`/`to`: RFC 3339 or Unix seconds; default: the last hour.
- `step`: seconds or `30s`, `5m`, `1h`, `1d`; rounded up to a minute while the range starts within
  the last 2 days, else to an hour; default about 60 points. At most 30 days and 1440 points
  (`400` beyond); an unknown `component` is `404`.
- The answer keeps the health view (`components` with containers, `scale`) and adds `requests`:
  `from`, `to`, `step`, `resolution` (60 or 3600), `total`, `components[]` (one per routed
  component) and `points[]` (every step, empty ones included). Each has `requests`,
  `status_2xx` … `status_5xx`, `mean_ms`, `p50_ms`, `p95_ms`, `p99_ms` (`null` without requests).
- Percentiles are interpolated within the summed latency buckets: exact to the bucket, correct
  across gateways and steps.

CLI: `opngw app metrics shop -e production --since 6h --step 15m [--component api] [--json]`.
Console: the application's Overview (environment and range 1h/24h/7d/30d as URL parameters
`menv`, `mrange`).

## API versions and the developer portal (ADR-0082 addendum 2026-12-06)

The version of an `api` component's API is the `info.version` of its `openapi:` document. When a
deployment goes live, each document is recorded as a version of its environment with the newest
deployment that carried it; a changed document under the same `info.version` is another
revision (`revisions > 1`: bump `info.version` when the contract changes).

| Endpoint | What |
| --- | --- |
| `GET …/applications/{id}/apis` | Portal listing: per component `title`, `description`, `path`, `validation`, `environments[]` (`version`, `deployment`, `deployed_at`, `urls`, `operations`, `openapi_path`), the 20 newest `versions[]` (`version`, `live_in`, `environments`, `last_deployed_at`, `revisions`) |
| `GET …/applications/{id}/apis/versions?environment=&component=&offset=&limit=` | Every version, newest deployment first, with `live`, `digest`, `revisions`, `openapi_path`; `limit` 1–200 |
| `GET …/applications/{id}/environments/{env}/openapi/{component}?version=1.2.0` | The document of a version that went live there (without `version`: the live one) |

Console: the application's **APIs** tab (versions per environment, rendered reference, version
history paged by URL).
