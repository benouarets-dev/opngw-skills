#!/bin/sh
# Checks what is needed to build an application behind opngw. Reads only, changes nothing.
# Exit status 1 if a required tool is missing or a configured installation does not answer.
set -u

failed=0
ok() { printf 'ok       %s\n' "$*"; }
note() { printf 'optional %s\n' "$*"; }
missing() { printf 'MISSING  %s\n' "$*"; failed=1; }
has() { command -v "$1" >/dev/null 2>&1; }

for tool in openssl curl; do
  if has "$tool"; then ok "$tool"; else missing "$tool"; fi
done

if has opngw-gateway; then ok "opngw-gateway ($(opngw-gateway --version 2>/dev/null))"
elif has docker && docker image inspect "${OPNGW_REGISTRY:-opngw}/gateway:${OPNGW_TAG:-dev}" >/dev/null 2>&1; then
  ok "gateway image ${OPNGW_REGISTRY:-opngw}/gateway:${OPNGW_TAG:-dev}"
else missing "opngw-gateway or its image (skill opngw-install)"; fi

if has opngw; then ok "opngw ($(opngw --version 2>/dev/null))"
else note "opngw command line tool, for deployments (skill opngw-install)"; fi

runtimes=0
for tool in node uv go; do
  if has "$tool"; then ok "$tool (starter available)"; runtimes=1; fi
done
[ $runtimes = 1 ] || missing "node (>= 22), uv or go (>= 1.24) for a starter"

# A control plane is only needed for deployments. The token is sent to OPNGW_URL alone and, through
# stdin, never visible in the process list.
if [ -n "${OPNGW_URL:-}" ] && [ -n "${OPNGW_TOKEN:-}" ]; then
  case $OPNGW_URL in
    https://* | http://localhost[:/]* | http://127.0.0.1[:/]* | http://localhost | http://127.0.0.1)
      status=$(printf 'header = "Authorization: Bearer %s"\n' "$OPNGW_TOKEN" |
        curl -sS -o /dev/null -w '%{http_code}' ${OPNGW_CA_FILE:+--cacert "$OPNGW_CA_FILE"} \
          -K - "${OPNGW_URL%/}/api/v1/token")
      if [ "$status" = 200 ]; then ok "management API and token"
      else missing "management API or token (GET /api/v1/token answered $status)"; fi ;;
    *) missing "OPNGW_URL must be https (the token is not sent)" ;;
  esac
else note "OPNGW_URL and OPNGW_TOKEN, for deployments (skill opngw-config)"; fi

exit $failed
