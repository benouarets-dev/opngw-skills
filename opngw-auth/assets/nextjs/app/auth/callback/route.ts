// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

import { NextResponse, type NextRequest } from "next/server"
import * as client from "openid-client"

import { env } from "@/lib/env"
import { callbackUrl, oidc, sessionOf } from "@/lib/oidc"
import {
  SESSION_SECONDS,
  cookieOptions,
  open,
  pendingCookie,
  seal,
  sessionCookie,
  type Pending,
} from "@/lib/session"

/** The browser comes back with a code. State, nonce, issuer and signature are checked. */
export async function GET(request: NextRequest) {
  const pending = await open<Pending>(
    "pending",
    request.cookies.get(pendingCookie())?.value
  )
  if (!pending) return NextResponse.redirect(`${env.origin}/auth/login`)
  const url = new URL(callbackUrl())
  url.search = request.nextUrl.search
  let response: NextResponse
  try {
    const tokens = await client.authorizationCodeGrant(await oidc(), url, {
      pkceCodeVerifier: pending.verifier,
      expectedState: pending.state,
      expectedNonce: pending.nonce,
      idTokenExpected: true,
    })
    response = NextResponse.redirect(`${env.origin}${pending.next}`)
    response.cookies.set(
      sessionCookie(),
      await seal("session", sessionOf(tokens)),
      cookieOptions(SESSION_SECONDS)
    )
  } catch (error) {
    // E.g. access_denied: not a member of an organization.
    console.error("sign-in failed", error)
    response = NextResponse.redirect(`${env.origin}/?error=sign-in`)
  }
  response.cookies.delete({ name: pendingCookie(), path: "/" })
  return response
}
