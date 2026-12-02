// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

import { NextResponse, type NextRequest } from "next/server"

import { refresh } from "./lib/oidc"
import {
  SESSION_SECONDS,
  cookieOptions,
  open,
  seal,
  sessionCookie,
  type Session,
} from "./lib/session"

/** Renews the access token before a page is rendered (pages cannot set cookies). */
export async function proxy(request: NextRequest) {
  const name = sessionCookie()
  const session = await open<Session>("session", request.cookies.get(name)?.value)
  if (!session || session.expiresAt - 60 > Date.now() / 1000)
    return NextResponse.next()
  const renewed = await refresh(session)
  if (renewed) {
    const sealed = await seal("session", renewed)
    request.cookies.set(name, sealed)
    const response = NextResponse.next({ request })
    response.cookies.set(name, sealed, cookieOptions(SESSION_SECONDS))
    return response
  }
  request.cookies.delete(name)
  const response = NextResponse.next({ request })
  response.cookies.delete({ name, path: "/" })
  return response
}

export const config = {
  matcher: ["/((?!auth/|_next/static|_next/image|favicon.ico).*)"],
}
