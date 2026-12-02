#!/bin/sh
# SPDX-FileCopyrightText: 2026 Björn Benouarets
# SPDX-License-Identifier: MIT
# Local gateway for development: an own CA, a certificate for localhost, an API key and a
# gateway.toml in .opngw/. Run it again for a new key. Needs openssl.
#
#   sh setup.sh          the gateway runs on this machine
#   sh setup.sh docker   the gateway runs in compose.yaml next to this script
set -eu

mode=${1:-host}
case $mode in
  host) listen=127.0.0.1:8443 admin=127.0.0.1:9090 target=127.0.0.1:${PORT:-8000} files=$PWD/.opngw ;;
  docker) listen=0.0.0.0:8443 admin=127.0.0.1:9090 target=host.docker.internal:${PORT:-8000} files=/opngw ;;
  *) echo "usage: setup.sh [host|docker]" >&2; exit 2 ;;
esac

umask 077
dir=.opngw
mkdir -p "$dir"
echo '*' > "$dir/.gitignore"

if [ ! -f "$dir/ca.pem" ]; then
  openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 365 \
    -subj "/CN=opngw local CA" -addext "basicConstraints=critical,CA:TRUE" \
    -addext "keyUsage=critical,keyCertSign,cRLSign" \
    -keyout "$dir/ca-key.pem" -out "$dir/ca.pem" 2>/dev/null
fi
openssl req -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -subj "/CN=localhost" \
  -keyout "$dir/gateway-key.pem" -out "$dir/gateway.csr" 2>/dev/null
printf '%s\n' 'subjectAltName=DNS:localhost,IP:127.0.0.1' 'extendedKeyUsage=serverAuth' \
  'authorityKeyIdentifier=keyid' > "$dir/extensions"
openssl x509 -req -in "$dir/gateway.csr" -CA "$dir/ca.pem" -CAkey "$dir/ca-key.pem" \
  -CAcreateserial -days 90 -extfile "$dir/extensions" -out "$dir/gateway.pem" 2>/dev/null
rm -f "$dir/gateway.csr" "$dir/extensions"

# Only the SHA-256 of the key's secret part is configured.
secret=$(openssl rand -hex 32)
hash=$(printf %s "$secret" | openssl dgst -sha256 | sed 's/.*= *//')
echo "opngw_live_localdev0001_$secret" > "$dir/api-key"

cat > "$dir/gateway.toml" <<TOML
[listener]
address = "$listen"
tls = { cert = "$files/gateway.pem", key = "$files/gateway-key.pem" }

[admin]
address = "$admin"

[[pool]]
name = "app"
targets = ["$target"]
health_check = { path = "/healthz" }

[[route]]
prefix = "/api"
pool = "app"
access = { api_key = { scopes = ["items:read"] } }
rate_limits = [{ key = "credential", requests = 100, window_seconds = 60 }]

[[api_key]]
id = "localdev0001"
sha256 = "$hash"
scopes = ["items:read"]
TOML

cat <<TEXT
Wrote $dir/ (git-ignored). Start the application with:

  export OPNGW_JWKS_URL=https://localhost:8443/.well-known/opngw/jwks.json
  export OPNGW_POOL_ID=app
  export OPNGW_CA_FILE=$PWD/$dir/ca.pem

API key: $dir/api-key
TEXT
