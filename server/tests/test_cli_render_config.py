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

try:
    import tomllib  # type: ignore[attr-defined]
except ModuleNotFoundError:  # pragma: no cover - Python < 3.11
    import tomli as tomllib  # type: ignore[import]

from opensandbox_server.cli import render_full_config


def test_render_full_config_emits_sections_and_dotted_keys(tmp_path):
    dest = render_full_config(tmp_path / "sandbox.toml")
    content = dest.read_text()

    for header in (
        "[server]",
        "[renew_intent]",
        "[runtime]",
        "[docker]",
        "[egress]",
        "[kubernetes]",
        "[agent_sandbox]",
        "[ingress]",
        "[ingress.gateway]",
        "[ingress.gateway.route]",
        "[storage]",
    ):
        assert f"\n{header}\n" in f"\n{content}"

    # Redis options are rendered as dotted keys, not as a nested table.
    assert 'redis.enabled = ""' in content
    assert "[renew_intent.redis]" not in content
    # Every rendered value is a placeholder: the file must still be valid TOML.
    parsed = tomllib.loads(content)
    assert parsed["renew_intent"]["redis"]["enabled"] == ""


def test_render_full_config_refuses_to_overwrite_without_force(tmp_path):
    dest = tmp_path / "sandbox.toml"
    dest.write_text("existing")
    with pytest.raises(FileExistsError):
        render_full_config(dest)
    render_full_config(dest, force=True)
    assert dest.read_text() != "existing"
