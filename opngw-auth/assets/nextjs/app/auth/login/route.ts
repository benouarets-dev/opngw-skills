// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

import { NextResponse, type NextRequest } from "next/server"

import { startSignIn } from "@/lib/oidc"
import {
  PENDING_SECONDS,
  cookieOptions,
  pendingCookie,
  seal,
} from "@/lib/session"

/** Only paths of this application: `//host` and `/\host` lead elsewhere. */
function local(path: string | null): string {
  return path && /^\/(?![/\\])/.test(path) ? path : "/"
}

/** Sends the browser to the sign-in pages. */
export async function GET(request: NextRequest) {
  const { url, pending } = await startSignIn(
    local(request.nextUrl.searchParams.get("next"))
  )
  const response = NextResponse.redirect(url)
  response.cookies.set(
    pendingCookie(),
    await seal("pending", pending),
    cookieOptions(PENDING_SECONDS)
  )
  return response
}
