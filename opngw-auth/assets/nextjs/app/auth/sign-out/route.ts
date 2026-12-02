// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

import { NextResponse, type NextRequest } from "next/server"
import * as client from "openid-client"

import { env } from "@/lib/env"
import { oidc, signOutUrl } from "@/lib/oidc"
import { open, sessionCookie, type Session } from "@/lib/session"

/** Signs out here and at the directory. POST with the own origin only, so no other page can do it. */
export async function POST(request: NextRequest) {
  if (request.headers.get("origin") !== env.origin)
    return new NextResponse(null, { status: 403 })
  const session = await open<Session>(
    "session",
    request.cookies.get(sessionCookie())?.value
  )
  if (session?.refreshToken)
    await client
      .tokenRevocation(await oidc(), session.refreshToken)
      .catch(() => {})
  const response = NextResponse.redirect(await signOutUrl(), 303)
  response.cookies.delete({ name: sessionCookie(), path: "/" })
  return response
}
