# SPDX-FileCopyrightText: 2026 Björn Benouarets
# SPDX-License-Identifier: MIT

import os
from typing import Annotated

import jwt
import uvicorn
from fastapi import Depends, FastAPI, Header, HTTPException
from pydantic import BaseModel, Field

import identity

app = FastAPI()
items = [{"id": 1, "name": "first"}]


def caller(x_opngw_identity: Annotated[str | None, Header()] = None) -> dict:
    try:
        return identity.verify(x_opngw_identity or "")
    except (jwt.InvalidTokenError, OSError):
        raise HTTPException(401, "unauthorized") from None


def need(scope: str):
    def check(who: Annotated[dict, Depends(caller)]) -> dict:
        if scope not in who.get("scopes", []):
            raise HTTPException(403, "insufficient_scope")
        return who

    return Depends(check)


class NewItem(BaseModel):
    name: str = Field(min_length=1, max_length=100)


@app.get("/healthz")
def healthz():
    return {"status": "ok"}


@app.get("/api/me")
def me(who: Annotated[dict, Depends(caller)]):
    return {key: who.get(key) for key in ("sub", "auth_method", "scopes")}


@app.get("/api/items", dependencies=[need("items:read")])
def list_items():
    return items


@app.post("/api/items", status_code=201, dependencies=[need("items:write")])
def add_item(item: NewItem):
    items.append({"id": len(items) + 1, "name": item.name})
    return items[-1]


if __name__ == "__main__":
    host, port = os.environ.get("HOST", "127.0.0.1"), int(os.environ.get("PORT", "8000"))
    uvicorn.run(app, host=host, port=port, log_level="warning")
