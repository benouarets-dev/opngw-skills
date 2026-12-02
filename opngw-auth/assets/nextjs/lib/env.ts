// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

/** A required setting; without it the application does not start working (fail closed). */
function required(name: string): string {
  const value = process.env[name]
  if (!value) throw new Error(`${name} is not set`)
  return value
}

export const env = {
  get issuer() {
    return new URL(required("OIDC_ISSUER"))
  },
  get clientId() {
    return required("OIDC_CLIENT_ID")
  },
  get clientSecret() {
    return required("OIDC_CLIENT_SECRET")
  },
  get origin() {
    return new URL(required("APP_ORIGIN")).origin
  },
  get api() {
    return required("API_URL")
  },
  get sessionKey() {
    const key = Buffer.from(required("SESSION_SECRET"), "base64")
    if (key.length !== 32) throw new Error("SESSION_SECRET is not 32 bytes in base64")
    return key
  },
}

export const secure = () => env.origin.startsWith("https://")
