// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

import { getSession } from "@/lib/auth"

export default async function Home({
  searchParams,
}: {
  searchParams: Promise<{ error?: string }>
}) {
  const [{ error }, session] = await Promise.all([searchParams, getSession()])
  if (!session)
    return (
      <main>
        {error && <p role="alert">Signing in did not work.</p>}
        {/* A plain link: the router must not prefetch it. */}
        <a href="/auth/login">Sign in</a>
      </main>
    )
  return (
    <main>
      <p>
        {session.name ?? session.subject}
        {session.organization && ` (${session.organization.name})`}
      </p>
      <a href="/orders">Orders</a>
      <form action="/auth/sign-out" method="post">
        <button type="submit">Sign out</button>
      </form>
    </main>
  )
}
