// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

import { EncryptJWT, jwtDecrypt } from "jose"

import { env, secure } from "./env"

/** Who is signed in, with the tokens. Lives in an encrypted cookie; browser code never sees it. */
export interface Session {
  subject: string
  name?: string
  email?: string
  /** Organization the person works for. */
  organization?: { id: string; name: string }
  accessToken: string
  refreshToken?: string
  /** End of the access token, seconds. */
  expiresAt: number
}

/** A started sign-in, until the browser comes back. */
export interface Pending {
  verifier: string
  state: string
  nonce: string
  /** Path to continue at. */
  next: string
}

const DAY = 24 * 3600
export const SESSION_SECONDS = 30 * DAY
export const PENDING_SECONDS = 30 * 60

// Without https (development only) browsers do not accept the prefix.
export const sessionCookie = () => (secure() ? "__Host-session" : "session")
export const pendingCookie = () => (secure() ? "__Host-sign-in" : "sign-in")

export const cookieOptions = (maxAge: number) => ({
  httpOnly: true,
  secure: secure(),
  sameSite: "lax" as const,
  path: "/",
  maxAge,
})

export function seal(kind: "session" | "pending", value: Session | Pending) {
  return new EncryptJWT({ value })
    .setProtectedHeader({ alg: "dir", enc: "A256GCM" })
    .setAudience(kind)
    .setIssuedAt()
    .setExpirationTime(
      `${kind === "session" ? SESSION_SECONDS : PENDING_SECONDS}s`
    )
    .encrypt(env.sessionKey)
}

export async function open<T extends Session | Pending>(
  kind: "session" | "pending",
  sealed: string | undefined
): Promise<T | null> {
  if (!sealed) return null
  try {
    const { payload } = await jwtDecrypt(sealed, env.sessionKey, {
      audience: kind,
      contentEncryptionAlgorithms: ["A256GCM"],
      keyManagementAlgorithms: ["dir"],
    })
    return payload.value as T
  } catch {
    return null
  }
}
