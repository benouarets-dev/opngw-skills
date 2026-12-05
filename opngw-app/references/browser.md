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
`closeSession`, `history`, `limits` and `quickAction(action, body)` → `Response`. Live View,
`script`, `devtools.*`, `recording`, `guardrails`, `outboundByHost` throw `unsupported_in_opngw`.

## Containers (SDK)

`browser("browser")` (TS), `env.Browser("browser")` (Go), `env.browser("browser")` (Python,
Rust): `acquire(keepAliveMs?)` → session id, `webSocketUrl(id)` (Go `WebSocketURL`, Python and
Rust `websocket_url`; for `puppeteer.connect({
browserWSEndpoint })`, Playwright `connectOverCDP`, chromedp, pyppeteer), `sessions`, `history`,
`limits`, `getSession`, `closeSession`, and the quick actions. `opngw dev` answers
`unsupported_in_dev` (501).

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
- Browsers reach the internet like the runner's containers, never the environments' networks.
