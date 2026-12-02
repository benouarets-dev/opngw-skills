// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

import http from "node:http"

import { identity } from "./identity.mjs"

const items = [{ id: 1, name: "first" }]
const MAX_BODY = 64 * 1024

class HttpError extends Error {
  constructor(status, code) {
    super(code)
    this.status = status
  }
}

async function caller(req) {
  try {
    return await identity(req)
  } catch {
    throw new HttpError(401, "unauthorized")
  }
}

function need(who, scope) {
  if (!who.scopes?.includes(scope)) throw new HttpError(403, "insufficient_scope")
}

async function json(req) {
  const chunks = []
  let size = 0
  for await (const chunk of req) {
    size += chunk.length
    if (size > MAX_BODY) throw new HttpError(413, "payload_too_large")
    chunks.push(chunk)
  }
  try {
    return JSON.parse(Buffer.concat(chunks))
  } catch {
    throw new HttpError(400, "bad_request")
  }
}

async function handle(req) {
  const { pathname } = new URL(req.url, "http://localhost")
  const route = `${req.method} ${pathname}`
  if (route === "GET /healthz") return [200, { status: "ok" }]

  const who = await caller(req)
  switch (route) {
    case "GET /api/me":
      return [200, { sub: who.sub, auth_method: who.auth_method, scopes: who.scopes }]
    case "GET /api/items":
      need(who, "items:read")
      return [200, items]
    case "POST /api/items": {
      need(who, "items:write")
      const { name } = (await json(req)) ?? {}
      if (typeof name !== "string" || !name || name.length > 100) throw new HttpError(422, "invalid_name")
      const item = { id: items.length + 1, name }
      items.push(item)
      return [201, item]
    }
    default:
      throw new HttpError(404, "not_found")
  }
}

const server = http.createServer(async (req, res) => {
  let status, body
  try {
    ;[status, body] = await handle(req)
  } catch (err) {
    status = err instanceof HttpError ? err.status : 500
    body = { error: err instanceof HttpError ? err.message : "internal" }
    if (status === 500) console.error(req.headers["x-request-id"], err)
  }
  res.writeHead(status, { "content-type": "application/json" })
  res.end(JSON.stringify(body))
})

const host = process.env.HOST ?? "127.0.0.1"
const port = Number(process.env.PORT ?? 8000)
server.listen(port, host, () => console.log(`listening on ${host}:${port}`))
