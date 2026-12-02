// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

// Verifies the X-Opngw-Identity header (EdDSA JWS of the gateway).
import { readFileSync } from "node:fs"
import https from "node:https"
import { createRemoteJWKSet, customFetch, jwtVerify } from "jose"

function required(name) {
  const value = process.env[name]
  if (!value) throw new Error(`${name} is not set`)
  return value
}

const url = new URL(required("OPNGW_JWKS_URL"))
if (url.protocol !== "https:") throw new Error("OPNGW_JWKS_URL must be https")
const audience = required("OPNGW_POOL_ID")
const ca = process.env.OPNGW_CA_FILE ? readFileSync(process.env.OPNGW_CA_FILE) : undefined

// fetch() has no CA option; only needed with a private CA.
const fetchWithCa = (target, { signal }) =>
  new Promise((resolve, reject) => {
    https
      .get(target, { ca, signal }, (res) => {
        const chunks = []
        res.on("data", (chunk) => chunks.push(chunk))
        res.on("error", reject)
        res.on("end", () => resolve(new Response(Buffer.concat(chunks), { status: res.statusCode })))
      })
      .on("error", reject)
  })

const jwks = createRemoteJWKSet(url, ca ? { [customFetch]: fetchWithCa } : {})

/** The verified identity of a request; throws if the header is missing or not acceptable. */
export async function identity(req) {
  const header = req.headers["x-opngw-identity"]
  if (typeof header !== "string") throw new Error("no identity header")
  const { payload } = await jwtVerify(header, jwks, {
    issuer: "opngw",
    audience,
    algorithms: ["EdDSA"],
    typ: "opngw-identity+jwt",
    requiredClaims: ["sub", "iat", "exp"],
    clockTolerance: 5,
  })
  return payload
}
