# syntax=docker/dockerfile:1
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


FROM opensandbox/code-interpreter-base:v1.2.0

ARG TARGETARCH
# Prebuilt binary from https://github.com/AkihiroSuda/clone3-workaround/releases/tag/v1.0.0 (amd64 only).
# The binary is linked against libseccomp (runtime package libseccomp2 on Ubuntu).
# libseccomp2 is installed on every arch (it is a tiny runtime library, already part of most Ubuntu images).
RUN apt-get update \
    && apt-get install -y --no-install-recommends libseccomp2='2.5.5-*' \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*
RUN set -eux; \
    if [ "${TARGETARCH}" = "amd64" ]; then \
        curl -fsSL -o /usr/local/bin/clone3-workaround \
            https://github.com/AkihiroSuda/clone3-workaround/releases/download/v1.0.0/clone3-workaround.x86_64; \
        chmod 755 /usr/local/bin/clone3-workaround; \
    else \
        echo "Skipping clone3-workaround: upstream provides amd64/x86_64 binary only (TARGETARCH=${TARGETARCH})"; \
    fi

# Install Python kernels
RUN set -euo pipefail \
    && echo "Setting up ipykernel for Python 3.10, 3.11, 3.12, 3.13, 3.14" \
    && versions=("3.10" "3.11" "3.12" "3.13" "3.14") \
    && for version in "${versions[@]}"; do \
        echo "Setting up ipykernel for Python $version" \
        && . /opt/opensandbox/code-interpreter-env.sh python $version \
        && python3 --version \
        && python3 -m pip install --no-cache-dir ipykernel==7.3.0 jupyter==1.1.1 bash_kernel==0.10.0 --break-system-packages; \
    done \
    && echo "Setting up ipykernel complete"

# Install Java kernel
RUN set -euo pipefail \
    && echo "Setting up IJava kernel" \
    && curl -L https://github.com/SpencerPark/IJava/releases/download/v1.3.0/ijava-1.3.0.zip -o /tmp/ijava.zip \
    && mkdir -p /opt/ijava \
    && unzip -o /tmp/ijava.zip -d /opt/ijava \
    && rm -rf /tmp/ijava.zip \
    && echo "Setting up IJava kernel done"

# Install tslab for Node.js versions
RUN set -euo pipefail \
    && echo "Setting up tslab kernel" \
    && versions=("18" "20" "22") \
    && for version in "${versions[@]}"; do \
        echo "Setting up tslab for Node $version" \
        && . /opt/opensandbox/code-interpreter-env.sh node $version \
        && node --version \
        && npm --version \
        && npm install -g --save-exact tslab@1.0.22 \
        || exit 1; \
    done \
    && echo "Setting up tslab kernel done"

# Install Go tooling for gonb
RUN set -euo pipefail \
    && echo "Setting up gonb" \
    && versions=("1.25" "1.24" "1.23") \
    && for version in "${versions[@]}"; do \
        echo "Setting up gonb for Go $version" \
        && . /opt/opensandbox/code-interpreter-env.sh go $version \
        && go version \
        && go install github.com/janpfeifer/gonb@latest \
        && go install golang.org/x/tools/cmd/goimports@latest \
        && go install golang.org/x/tools/gopls@latest; \
    done \
    && echo "Setting up gonb done"

ENV JUPYTER_HOST=http://127.0.0.1:44771 \
    JUPYTER_PORT=44771 \
    JUPYTER_TOKEN=opensandboxcodeinterpreterjupyter \
    PYTHON_VERSION=3.14 \
    NODE_VERSION=22 \
    GO_VERSION=1.25 \
    JAVA_VERSION=21

COPY scripts/code-interpreter.sh /opt/opensandbox/code-interpreter.sh
COPY scripts/jupyter_notebook_config.py /root/.jupyter/
RUN chmod +x /opt/opensandbox/code-interpreter.sh

WORKDIR /workspace

# Sandbox image: intentionally root (explicit). execd runs commands as caller-selected
# uid/gid (components/execd/pkg/runtime/command.go buildCredential needs CAP_SETUID),
# bootstrap installs the egress CA system-wide, and the kernels/config live under
# /root (/root/.jupyter, /root/.bashrc, `jupyter --allow-root` in
# scripts/code-interpreter.sh). Sandboxes run with no_new_privileges and dropped
# capabilities, so a non-root USER + sudo is not workable.
USER root

# Jupyter (started by code-interpreter.sh on 127.0.0.1:44771) serves /api unauthenticated.
HEALTHCHECK --interval=30s --timeout=5s --start-period=60s --retries=3 \
    CMD ["curl", "-fsS", "-o", "/dev/null", "http://127.0.0.1:44771/api"]

ENTRYPOINT ["/opt/opensandbox/code-interpreter.sh"]
