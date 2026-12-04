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

FROM golang:1.25.9-bookworm AS builder

WORKDIR /workspace

ARG VERSION=dev
ARG GIT_COMMIT=unknown
ARG BUILD_TIME=unknown
ARG GOFLAGS=
ARG LDFLAGS=
ARG CGO_ENABLED=0
ARG CC=
ARG CXX=
ARG CFLAGS=
ARG CXXFLAGS=
ARG CGO_CFLAGS=
ARG CGO_CXXFLAGS=
ARG CGO_LDFLAGS=

# Copy only go mod/sum first for better caching
COPY components/egress/go.mod components/egress/go.sum ./components/egress/
# Bring internal module so replace ../internal works during download/build
COPY components/internal ./components/internal

WORKDIR /workspace/components/egress

# Static-ish build (no cgo by default) to simplify runtime deps.
RUN go mod download

# Copy the rest of the egress sources
COPY components/egress ./
RUN if [ -n "${CC}" ]; then export CC; fi; \
    if [ -n "${CXX}" ]; then export CXX; fi; \
    export CGO_ENABLED="${CGO_ENABLED}" \
           CGO_CFLAGS="${CGO_CFLAGS:-${CFLAGS}}" \
           CGO_CXXFLAGS="${CGO_CXXFLAGS:-${CXXFLAGS}}" \
           CGO_LDFLAGS="${CGO_LDFLAGS}"; \
    go build ${GOFLAGS} -trimpath -buildvcs=false \
    -ldflags "${LDFLAGS} -buildid= -B none \
              -X 'github.com/alibaba/opensandbox/internal/version.Version=${VERSION}' \
              -X 'github.com/alibaba/opensandbox/internal/version.BuildTime=${BUILD_TIME}' \
              -X 'github.com/alibaba/opensandbox/internal/version.GitCommit=${GIT_COMMIT}'" \
    -o /out/egress .

FROM debian:12.15-slim

# iptables is needed for DNS REDIRECT; ca-certificates for TLS to upstream resolvers.
# Packages are pinned to their Debian 12 (bookworm) upstream version; the trailing
# wildcard still lets the build pick up Debian security revisions of that version.
ARG DEBIAN_FRONTEND=noninteractive
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        iptables=1.8.9-* \
        iproute2=6.1.0-* \
        nftables=1.0.6-* \
        ca-certificates=20250419* \
        sudo=1.9.13p3-* \
        curl=7.88.1-* \
        wget=1.21.3-* \
        net-tools=2.10-* \
        dnsutils=1:9.18.* \
        netcat-openbsd=1.219-* \
        iputils-ping=3:20221126-* \
        traceroute=1:2.1.2-* \
        telnet=0.17+2.4-* \
        tcpdump=4.99.3-* \
        nmap=7.93+dfsg1-* \
        htop=3.2.2-* \
        procps=2:4.0.2-* \
        strace=6.1-* \
        lsof=4.95.0-* \
        python3=3.11.2-* \
        python3-pip=23.0.1+dfsg-* \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

# Python mitmproxy (transparent mode): mitmdump runs as user mitmproxy; iptables skips this uid.
RUN useradd -r -u 10042 -d /var/lib/mitmproxy -s /usr/sbin/nologin mitmproxy \
    && mkdir -p /var/lib/mitmproxy \
    && chown mitmproxy:mitmproxy /var/lib/mitmproxy \
    && pip3 install --no-cache-dir --break-system-packages 'mitmproxy==10.4.2' \
    && (command -v mitmdump && mitmdump --version) \
    && mkdir -p /var/egress/mitmscripts

COPY --from=builder /out/egress /egress

COPY components/egress/mitmscripts /var/egress/mitmscripts

# Policy server liveness (OPENSANDBOX_EGRESS_HTTP_ADDR, default :18080).
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD ["curl", "-fsS", "-o", "/dev/null", "http://127.0.0.1:18080/healthz"]

# The image defaults to an unprivileged user. The egress process itself must run as
# root to program iptables/nftables NAT rules (CAP_NET_ADMIN, see pkg/iptables) and
# to launch mitmdump as uid 10042 (pkg/mitmproxy/launch.go, CAP_SETUID/CAP_SETGID);
# sandboxes run with no_new_privileges, so file capabilities are not an option.
# The OpenSandbox server therefore starts this container explicitly as uid 0 with
# NET_ADMIN (Docker: user="0"; Kubernetes: runAsUser: 0). When running it by hand,
# pass `--user 0`.
RUN groupadd -r -g 10041 egress \
    && useradd -r -u 10041 -g egress -d /nonexistent -s /usr/sbin/nologin egress
USER egress

# Default entrypoint; expects OPENSANDBOX_NETWORK_POLICY env at runtime.
ENTRYPOINT ["/egress"]
