// SPDX-FileCopyrightText: 2026 Björn Benouarets
// SPDX-License-Identifier: MIT

import { api, requireSession } from "@/lib/auth"

/** Data of the API behind the gateway; the gateway and the API decide what the person may see. */
export default async function Orders() {
  await requireSession("/orders")
  const response = await api("/orders")
  if (!response.ok) return <p role="alert">{`The API answered ${response.status}.`}</p>
  return <pre>{await response.text()}</pre>
}
