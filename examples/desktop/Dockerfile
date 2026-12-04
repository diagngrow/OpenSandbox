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

FROM ubuntu:22.04

# Default to English; install locale support first, then other deps
ENV DEBIAN_FRONTEND=noninteractive \
    LANG=en_US.UTF-8 \
    LC_ALL=en_US.UTF-8 \
    LANGUAGE=en_US:en

#----------------------
# Install locales first, then remaining dependencies
# Packages pinned to their Ubuntu 22.04 (jammy) upstream versions.
RUN apt-get update \
    && apt-get install -y --no-install-recommends locales='2.35-*' \
    && locale-gen en_US.UTF-8 \
    && update-locale LANG=en_US.UTF-8 LC_ALL=en_US.UTF-8 LANGUAGE=en_US:en \
    && apt-get install -y \
        python3='3.10.6-*' \
        python3-pip='22.0.2+dfsg-*' \
        python3-websockify='0.10.0+dfsg1-*' \
        xvfb='2:21.1.4-*' \
        x11vnc='0.9.16-*' \
        xfce4='4.16*' \
        xfce4-terminal='0.8.10-*' \
        dbus-x11='1.12.20-*' \
        xterm='372-*' \
        novnc='1:1.0.0-*' \
        fonts-dejavu-core='2.37-*' \
        net-tools='1.60+git20181103.0eebece-*' \
        ca-certificates='20261130ubuntu0.22.04*' \
        --no-install-recommends \
    && sed -i 's/DEFAULT_LOCALE = null;/DEFAULT_LOCALE = "en";/' /usr/share/novnc/app/localization.js \
    && rm -rf /var/lib/apt/lists/*

# Precreate X11 stuff
RUN mkdir -p /tmp/.X11-unix
RUN chmod 1777 /tmp/.X11-unix

#----------------------
# Create a non-root user
RUN groupadd -r desktop && useradd -r -g desktop -G audio,video desktop \
    && mkdir -p /home/desktop && chown -R desktop:desktop /home/desktop

#----------------------
# Configure user, etc

WORKDIR /home/desktop

USER desktop

# OpenSandbox injects execd (port 44772) into every sandbox; /ping answers 200,
# or 401 when an access token is configured: both mean the sandbox is up.
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
    CMD ["python3", "-c", "import urllib.request, urllib.error\ntry:\n    urllib.request.urlopen('http://127.0.0.1:44772/ping', timeout=4)\nexcept urllib.error.HTTPError as e:\n    raise SystemExit(0 if e.code == 401 else 1)"]

# Default to bash
CMD ["bash"]
