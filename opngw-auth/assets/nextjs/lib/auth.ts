// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

import "server-only"

import { cookies } from "next/headers"
import { redirect } from "next/navigation"
import { cache } from "react"

import { env } from "./env"
import { open, sessionCookie, type Session } from "./session"

/** The signed-in person, or `null`. */
export const getSession = cache(async () =>
  open<Session>("session", (await cookies()).get(sessionCookie())?.value)
)

/** The signed-in person; others sign in first and come back to `path`. */
export async function requireSession(path: string): Promise<Session> {
  const session = await getSession()
  if (!session) redirect(`/auth/login?next=${encodeURIComponent(path)}`)
  return session
}

/** Calls the API behind the gateway as the signed-in person (server only). */
export async function api(path: string, init: RequestInit = {}) {
  const session = await getSession()
  if (!session) throw new Error("not signed in")
  const headers = new Headers(init.headers)
  headers.set("authorization", `Bearer ${session.accessToken}`)
  return fetch(`${env.api}${path}`, { ...init, headers, cache: "no-store" })
}
