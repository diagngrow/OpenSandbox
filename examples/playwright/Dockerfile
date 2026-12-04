# Copyright 2025 Alibaba Group Holding Ltd.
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

FROM debian:12.15-slim

#----------------------
# Install all prerequisite packages in one layer (pinned to Debian 12 versions)
RUN apt-get update && apt-get install -y \
    python3='3.11.2-*' \
    python3-pip='23.0.1+dfsg-*' \
    python3-venv='3.11.2-*' \
    wget='1.21.3-*' \
    ca-certificates='20250419*' \
    curl='7.88.1-*' \
    git='1:2.39.5-*' \
    nodejs='18.20.4+dfsg-*' \
    npm='9.2.0~ds1-*' \
    --no-install-recommends \
    && rm -rf /var/lib/apt/lists/*

#----------------------
# Create a non-root user and browser cache dir early (needed before chown)
RUN groupadd -r playwright && useradd -r -g playwright playwright \
    && mkdir -p /home/playwright /ms-playwright \
    && chown -R playwright:playwright /home/playwright /ms-playwright

#----------------------
# Install Playwright and browser binaries
# Use an isolated venv to avoid PEP 668 issues
ENV PLAYWRIGHT_BROWSERS_PATH=/ms-playwright

RUN python3 -m venv /venv \
    && /venv/bin/pip install --no-cache-dir pip==26.3 \
    && /venv/bin/pip install --no-cache-dir playwright==1.65.3 \
    && npm install -g @playwright/mcp@0.0.86 \
    && /venv/bin/playwright install --with-deps chromium

ENV PATH="/venv/bin:${PATH}"

#----------------------
# Configure user, etc

WORKDIR /home/playwright

USER playwright

# OpenSandbox injects execd (port 44772) into every sandbox; /ping answers 200,
# or 401 when an access token is configured: both mean the sandbox is up.
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
    CMD code=$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:44772/ping) \
        && { [ "$code" = 200 ] || [ "$code" = 401 ]; }

# Default to bash
CMD ["bash"]
