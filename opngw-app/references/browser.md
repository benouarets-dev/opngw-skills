# Browser Run (`kind: browser`)

Headless Chromium like Cloudflare Browser Run / Browser Rendering (opngw ADR-0130). A session is
a container of its own on the environment's runner (Chromium's headless shell, 1 CPU, 1 GiB),
removed when it ends; nothing runs without a session.

```text
resources:
  browser: { kind: browser, binding: BROWSER }   # binding: the name in env of isolates
```

Wrangler: `browser = { binding = "BROWSER" }` (or `"browser": { "binding": "BROWSER" }`)
translates to that resource.

## Isolates (Workers code)

`@cloudflare/puppeteer` and `@cloudflare/playwright` work unchanged:

```ts
import puppeteer from "@cloudflare/puppeteer"
const browser = await puppeteer.launch(env.BROWSER, { keep_alive: 120000 })
const page = await browser.newPage()
await page.goto(url)
const png = await page.screenshot()
await browser.close()
```

`acquire`, `connect(env.BROWSER, sessionId)`, `sessions`, `history`, `limits` of both libraries
work. The binding itself has `fetch` (Cloudflare's `/v1/devtools/browser…` paths),
`acquire({ keepAlive })`, `launch`, `connectSession`, `listSessions`, `getSession`,
`closeSession`, `history`, `limits`, `quickAction(action, body)` → `Response` and
`getLiveView(sessionId, { targetId, mode, liveViewUrlExpiresInMs })` → `{ liveViewUrl,
devtoolsFrontendUrl, expiresAt }`. `script`, `devtools.*`, `recording`, `guardrails`,
`outboundByHost` throw `unsupported_in_opngw`.

## Containers (SDK)

`browser("browser")` (TS), `env.Browser("browser")` (Go, C#), `env.browser("browser")` (Python,
Rust, Java): `acquire(keepAliveMs?)` → session id (C# `AcquireAsync(TimeSpan?)`), `webSocketUrl(id)`
(Go and C# `WebSocketURL`/`WebSocketUrl`, Python and Rust `websocket_url`; for `puppeteer.connect({
browserWSEndpoint })`, Playwright `connectOverCDP`, chromedp, pyppeteer), `sessions`, `history`,
`limits`, `getSession`, `closeSession`, the quick actions and the signed Live View URL
`liveViewUrl(id, { targetId, mode, expiresInMs })` (Go `LiveViewURL(ctx, id, LiveViewOptions)`,
Python `live_view_url(id, target_id=, mode=, expires_in_ms=)`, Rust
`live_view_url(&id, &LiveViewOptions)`, C# `LiveViewUrlAsync(id, LiveViewOptions)`, Java
`liveViewUrl(id, LiveViewOptions)`). `opngw dev` answers `unsupported_in_dev` (501).

## Live View

- A signed URL (`mode` `view` or `interactive`, 5 min to connect by default, at most 1 h) opens
  the console page `/browser/live/<token>`; no sign-in, so treat it as a credential.
  Interactive use is audited.
- Console: application → environment → **Browser sessions** (open sessions with pages, history,
  limits, close, watch, take control). API: `GET …/environments/{e}/browser/sessions`,
  `DELETE …/sessions/{id}` (config:deploy), `POST …/sessions/{id}/live_url`, WebSocket
  `…/sessions/{id}/live?mode=view|interactive` (bearer token; view needs config:read,
  interactive config:deploy) and `/api/v1/browser/live/<token>`.

## Quick actions

`content` (HTML), `screenshot` (bytes; `screenshotOptions`, `selector`, `scrollPage`), `pdf`
(bytes; `pdfOptions`), `markdown`, `links` (`visibleLinksOnly`, `excludeExternalLinks`),
`scrape` (`elements: [{ selector }]`), `snapshot` (`formats`, ≥ 2), `accessibilityTree`.
Common body: `url` or `html`, `gotoOptions` (`waitUntil` load/domcontentloaded/networkidle0/2,
`timeout` ≤ 60 s), `waitForSelector`, `waitForTimeout`, `actionTimeout` (≤ 120 s), `viewport`,
`userAgent`, `setExtraHTTPHeaders`, `setJavaScriptEnabled`, `emulateMediaType`, `cookies`,
`authenticate`, `reject|allowResourceTypes`, `reject|allowRequestPattern`, `addScriptTag`,
`addStyleTag`, `bestAttempt`. Unknown keys → 400. JSON answers: `{success, result, meta: {status,
title, finalUrl}, errors}`; failures `{success: false, errors: [{code, message}]}` (2000 invalid,
2001 rate limit + `Retry-After`, 2002 page/timeout, 2003 `json` → 501: needs Workers AI, M30).
`X-Browser-Ms-Used` on every answer. `crawl` does not exist.

## Sessions and limits

- `keep_alive` default 60 s, 10 s … tenant maximum (default 10 min, at most 20 min); a session
  without a connection for that long ends (`closeReason` 2 `BrowserIdle`).
- Close reasons in `history` (last 100): 1 `NormalClosure`, 2 `BrowserIdle`, 3 `BrowserCrashed`,
  4 `SessionEvicted`.
- Tenant limits (`GET /api/v1/tenants/{t}/browser/limits`; `PUT` by platform admins only):
  `max_concurrent_sessions` 10 (≤ 200), `new_sessions_per_minute` 60 (≤ 180),
  `max_keep_alive_ms` 600000 (≤ 1200000), `quick_actions_per_minute` 600 (≤ 1800); enforced per
  runner. Over a limit: 429 `Rate limit exceeded` / `too_many_sessions`.
- Egress: browsers reach **public addresses only** (an HTTP proxy in the runner's agent;
  RFC 1918, loopback, link-local incl. 169.254.169.254, CGNAT, ULA, the runner's own and the
  control plane's addresses are refused: 403 page or `net::ERR_TUNNEL_CONNECTION_FAILED`,
  quick actions 422 code 2002; the runner host resolves names, an unknown name or a host that
  does not answer is a 502 page instead). Private networks per environment only by the installation's
  operators: `PUT /api/v1/tenants/{t}/applications/{a}/environments/{e}/browser/egress`
  `{"allow_networks": ["10.0.5.0/24"]}` (≥ /8 IPv4, ≥ /16 IPv6, at most 32).
