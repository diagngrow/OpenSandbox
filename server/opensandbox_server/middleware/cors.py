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

"""CORS policy derived from ``server.cors_allow_origins``."""

from __future__ import annotations

from typing import Any, Sequence

CORS_ALLOWED_METHODS = ["GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"]


def build_cors_options(allowed_origins: Sequence[str]) -> dict[str, Any] | None:
    """
    Build keyword arguments for Starlette's ``CORSMiddleware``.

    Returns ``None`` when no origin is configured: the middleware is then not
    installed and browsers refuse cross-origin calls (same-origin policy).
    A wildcard entry allows any origin but never with credentials, so a
    malicious site cannot ride on a user's ambient credentials.
    """
    origins = [origin for origin in allowed_origins if origin]
    if not origins:
        return None
    if "*" in origins:
        return {
            "allow_origins": ["*"],
            "allow_credentials": False,
            "allow_methods": CORS_ALLOWED_METHODS,
            "allow_headers": ["*"],
        }
    return {
        "allow_origins": origins,
        "allow_credentials": True,
        "allow_methods": CORS_ALLOWED_METHODS,
        "allow_headers": ["*"],
    }
