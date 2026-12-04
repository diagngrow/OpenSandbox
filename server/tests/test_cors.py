# Copyright 2026 Alibaba Group Holding Ltd.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

import pytest
from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from fastapi.testclient import TestClient
from pydantic import ValidationError

from opensandbox_server.config import ServerConfig
from opensandbox_server.middleware.cors import build_cors_options


def _client(origins: list[str]) -> TestClient:
    app = FastAPI()

    @app.get("/ping")
    def ping() -> dict[str, str]:
        return {"ok": "yes"}

    options = build_cors_options(ServerConfig(cors_allow_origins=origins).cors_allow_origins)
    if options is not None:
        app.add_middleware(CORSMiddleware, **options)
    return TestClient(app)


def test_cors_disabled_by_default():
    assert ServerConfig().cors_allow_origins == []
    assert build_cors_options([]) is None

    resp = _client([]).get("/ping", headers={"Origin": "https://evil.example"})
    assert resp.status_code == 200
    assert "access-control-allow-origin" not in resp.headers


def test_cors_explicit_origin_allowed_and_others_rejected():
    client = _client(["https://console.example.com/"])

    allowed = client.get("/ping", headers={"Origin": "https://console.example.com"})
    assert allowed.headers["access-control-allow-origin"] == "https://console.example.com"
    assert allowed.headers["access-control-allow-credentials"] == "true"

    denied = client.get("/ping", headers={"Origin": "https://evil.example"})
    assert "access-control-allow-origin" not in denied.headers


def test_cors_wildcard_never_allows_credentials():
    options = build_cors_options(["*"])
    assert options is not None
    assert options["allow_origins"] == ["*"]
    assert options["allow_credentials"] is False

    resp = _client(["*"]).get("/ping", headers={"Origin": "https://any.example"})
    assert resp.headers["access-control-allow-origin"] == "*"
    assert "access-control-allow-credentials" not in resp.headers


@pytest.mark.parametrize("origin", ["console.example.com", "https://a.example/path", "ftp://x"])
def test_cors_rejects_malformed_origins(origin):
    with pytest.raises(ValidationError):
        ServerConfig(cors_allow_origins=[origin])
