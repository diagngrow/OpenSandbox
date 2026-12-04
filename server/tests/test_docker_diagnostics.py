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

from types import SimpleNamespace

from opensandbox_server.services.docker_diagnostics import DockerDiagnosticsMixin


class _FakeDiagnostics(DockerDiagnosticsMixin):
    def __init__(self, container):
        self._container = container

    def _get_container_by_sandbox_id(self, sandbox_id):
        return self._container


def _container(attrs):
    return SimpleNamespace(id="abcdef1234567890", name="sandbox-sid", attrs=attrs)


def test_get_sandbox_inspect_full_output():
    attrs = {
        "State": {
            "Status": "running",
            "Running": True,
            "Paused": False,
            "OOMKilled": False,
            "ExitCode": 0,
            "StartedAt": "2026-01-01T00:00:00Z",
            "FinishedAt": "0001-01-01T00:00:00Z",
            "Error": "boom",
        },
        "Config": {
            "Image": "python:3.12",
            "Labels": {"b": "2", "a": "1"},
            "Env": ["PATH=/usr/bin", "API_TOKEN=secret", "NOVALUE"],
        },
        "NetworkSettings": {
            "Networks": {"bridge": {"IPAddress": "172.17.0.2"}, "other": None},
            "Ports": {
                "8080/tcp": [{"HostIp": "0.0.0.0", "HostPort": "40000"}],
                "44772/tcp": None,
            },
        },
        "HostConfig": {"NanoCpus": 1_500_000_000, "Memory": 512 * 1024 * 1024, "PidsLimit": 64},
    }
    output = _FakeDiagnostics(_container(attrs)).get_sandbox_inspect("sid")

    assert output.splitlines() == [
        "Container ID:   abcdef123456",
        "Name:           sandbox-sid",
        "Image:          python:3.12",
        "Status:         running",
        "Running:        True",
        "Paused:         False",
        "OOMKilled:      False",
        "Exit Code:      0",
        "Started At:     2026-01-01T00:00:00Z",
        "Finished At:    0001-01-01T00:00:00Z",
        "Error:          boom",
        "",
        "Resources:",
        "  CPU:          1.50 cores",
        "  Memory:       512 MiB",
        "  PIDs Limit:   64",
        "",
        "Network:",
        "  bridge: 172.17.0.2",
        "  other: N/A",
        "",
        "Ports:",
        "  8080/tcp -> 0.0.0.0:40000",
        "  44772/tcp (not bound)",
        "",
        "Labels:",
        "  a=1",
        "  b=2",
        "",
        "Environment:",
        "  PATH=/usr/bin",
        "  API_TOKEN=***",
        "  NOVALUE",
    ]


def test_get_sandbox_inspect_minimal_output():
    output = _FakeDiagnostics(_container({})).get_sandbox_inspect("sid")

    assert output.splitlines() == [
        "Container ID:   abcdef123456",
        "Name:           sandbox-sid",
        "Image:          N/A",
        "Status:         unknown",
        "Running:        False",
        "Paused:         False",
        "OOMKilled:      False",
        "Exit Code:      N/A",
        "Started At:     N/A",
        "Finished At:    N/A",
        "",
        "Resources:",
        "",
        "Network:",
    ]
