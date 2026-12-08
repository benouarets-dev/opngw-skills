#!/usr/bin/env bash
# Body length of every SKILL.md: the agent skills format keeps a skill's body under 500 lines
# (checked by opngw's `cargo test --test api skills`). Warns from 480 lines, so details move to
# references/ before a merge is blocked; fails from 500. Fast and without dependencies: run it
# before every skills commit (check.sh runs it first).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
WARN="${OPNGW_SKILL_WARN_LINES:-480}"
LIMIT=500
status=0
for file in "$ROOT"/*/SKILL.md; do
  name="$(basename "$(dirname "$file")")"
  # The body: everything after the closing "---" of the front matter.
  lines="$(awk 'NR == 1 && $0 == "---" { front = 1; next } front && $0 == "---" { front = 0; body = 1; next } body { n++ } END { print n + 0 }' "$file")"
  if [ "$lines" -ge "$LIMIT" ]; then
    echo "error: $name/SKILL.md has $lines body lines (limit $LIMIT): move details to $name/references/" >&2
    status=1
  elif [ "$lines" -ge "$WARN" ]; then
    echo "warning: $name/SKILL.md has $lines body lines (limit $LIMIT): move details to $name/references/ soon" >&2
  fi
done
exit "$status"
