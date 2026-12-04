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
    curl='7.88.1-*' \
    ca-certificates='20250419*' \
    --no-install-recommends \
    && rm -rf /var/lib/apt/lists/*

#----------------------
# Install code-server (pinned release)
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
RUN curl -fsSL https://code-server.dev/install.sh | sh -s -- --version 4.146.0

#----------------------
# Create a non-root user
RUN groupadd -r vscode && useradd -r -g vscode vscode \
    && mkdir -p /home/vscode /workspace && chown -R vscode:vscode /home/vscode /workspace

#----------------------
# Configure user, etc

WORKDIR /workspace

USER vscode

# OpenSandbox injects execd (port 44772) into every sandbox; /ping answers 200,
# or 401 when an access token is configured: both mean the sandbox is up.
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
    CMD code=$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:44772/ping) \
        && { [ "$code" = 200 ] || [ "$code" = 401 ]; }

# Default to bash
CMD ["bash"]
