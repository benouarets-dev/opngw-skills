# SPDX-FileCopyrightText: 2026 Björn Benouarets
# SPDX-License-Identifier: MIT

"""Verifies the X-Opngw-Identity header (EdDSA JWS of the gateway)."""

import json
import os
import ssl
import threading
import time
import urllib.request

import jwt

JWKS_URL = os.environ["OPNGW_JWKS_URL"]
POOL_ID = os.environ["OPNGW_POOL_ID"]
if not JWKS_URL.startswith("https://") or not POOL_ID:
    raise RuntimeError("OPNGW_JWKS_URL must be https and OPNGW_POOL_ID must be set")

_TLS = ssl.create_default_context(cafile=os.environ.get("OPNGW_CA_FILE"))
_MAX_AGE = 300  # seconds a key set is used
_COOLDOWN = 10  # seconds between fetches for unknown keys
_lock = threading.Lock()
_keys: dict[str, jwt.PyJWK] = {}
_fetched = float("-inf")


def _key(kid: str) -> jwt.PyJWK:
    global _keys, _fetched
    with _lock:
        age = time.monotonic() - _fetched
        if age > _MAX_AGE or (kid not in _keys and age > _COOLDOWN):
            with urllib.request.urlopen(JWKS_URL, timeout=5, context=_TLS) as response:
                document = json.load(response)
            _keys = {k["kid"]: jwt.PyJWK(k) for k in document["keys"]}
            _fetched = time.monotonic()
        try:
            return _keys[kid]
        except KeyError:
            raise jwt.InvalidTokenError("unknown key") from None


def verify(header: str) -> dict:
    """The verified claims; raises jwt.InvalidTokenError if the header is not acceptable."""
    head = jwt.get_unverified_header(header)
    if head.get("typ") != "opngw-identity+jwt":
        raise jwt.InvalidTokenError("wrong type")
    return jwt.decode(
        header,
        _key(head.get("kid", "")),
        algorithms=["EdDSA"],
        issuer="opngw",
        audience=POOL_ID,
        leeway=5,
        options={"require": ["iss", "aud", "sub", "iat", "exp"]},
    )
