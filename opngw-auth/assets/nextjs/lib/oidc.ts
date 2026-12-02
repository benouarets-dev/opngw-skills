// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

import * as client from "openid-client"

import { env, secure } from "./env"
import type { Session } from "./session"

// Scopes of your API are registered for the application in the console.
const SCOPE = "openid profile email offline_access"

let configuration: Promise<client.Configuration> | undefined

/** Endpoints and keys of the directory, loaded once. */
export function oidc(): Promise<client.Configuration> {
  configuration ??= client
    .discovery(env.issuer, env.clientId, env.clientSecret, undefined, {
      // Development against http://localhost only.
      execute: secure() ? [] : [client.allowInsecureRequests],
    })
    .catch((error: unknown) => {
      configuration = undefined
      throw error
    })
  return configuration
}

export const callbackUrl = () => `${env.origin}/auth/callback`

/** Starts a sign-in: the address to send the browser to, and what to remember until it is back. */
export async function startSignIn(next: string) {
  const verifier = client.randomPKCECodeVerifier()
  const state = client.randomState()
  const nonce = client.randomNonce()
  const url = client.buildAuthorizationUrl(await oidc(), {
    redirect_uri: callbackUrl(),
    scope: SCOPE,
    code_challenge: await client.calculatePKCECodeChallenge(verifier),
    code_challenge_method: "S256",
    state,
    nonce,
  })
  return { url, pending: { verifier, state, nonce, next } }
}

/** A session from the answer of the token endpoint; `before` fills what a refresh leaves out. */
export function sessionOf(
  tokens: client.TokenEndpointResponse & client.TokenEndpointResponseHelpers,
  before?: Session
): Session {
  const claims = tokens.claims()
  const text = (name: string) =>
    typeof claims?.[name] === "string" ? (claims[name] as string) : undefined
  const id = text("org_id")
  const subject = claims?.sub ?? before?.subject
  if (!subject) throw new Error("no ID token")
  return {
    subject,
    name: text("name") ?? before?.name,
    email: text("email") ?? before?.email,
    organization: id
      ? { id, name: text("org_name") ?? id }
      : claims
        ? undefined
        : before?.organization,
    accessToken: tokens.access_token,
    refreshToken: tokens.refresh_token ?? before?.refreshToken,
    expiresAt: Math.floor(Date.now() / 1000) + (tokens.expires_in ?? 0),
  }
}

/** New tokens; `null` if the sign-in has ended. Refresh tokens rotate: keep the new session. */
export async function refresh(session: Session): Promise<Session | null> {
  if (!session.refreshToken) return null
  try {
    const tokens = await client.refreshTokenGrant(
      await oidc(),
      session.refreshToken
    )
    return sessionOf(tokens, session)
  } catch (error) {
    if (error instanceof client.ResponseBodyError) return null
    throw error
  }
}

/** Address that signs out at the directory as well. */
export async function signOutUrl() {
  return client.buildEndSessionUrl(await oidc(), {
    post_logout_redirect_uri: `${env.origin}/`,
  })
}
