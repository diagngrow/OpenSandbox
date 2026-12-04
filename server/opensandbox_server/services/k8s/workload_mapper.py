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

from __future__ import annotations

from typing import Any, Optional

from opensandbox_server.api.schema import ImageSpec, PlatformSpec, Sandbox, SandboxStatus
from opensandbox_server.services.constants import SANDBOX_ID_LABEL, SANDBOX_SNAPSHOT_ID_LABEL


def _is_opensandbox_label(label_key: str) -> bool:
    return label_key.split("/", 1)[0] == "opensandbox.io"


def _build_sandbox_from_workload(workload: Any, workload_provider: Any) -> Sandbox:
    if isinstance(workload, dict):
        metadata = workload.get("metadata", {})
        spec = workload.get("spec", {})
        labels = metadata.get("labels", {})
        creation_timestamp = metadata.get("creationTimestamp")
    else:
        metadata = workload.metadata
        spec = workload.spec
        labels = metadata.labels or {}
        creation_timestamp = metadata.creation_timestamp

    sandbox_id = labels.get(SANDBOX_ID_LABEL, "")
    snapshot_id = labels.get(SANDBOX_SNAPSHOT_ID_LABEL)
    expires_at = workload_provider.get_expiration(workload)
    status_info = workload_provider.get_status(workload)

    user_metadata = {
        k: v for k, v in labels.items() if not _is_opensandbox_label(k)
    }

    image_uri = ""
    entrypoint = []
    if isinstance(workload, dict):
        template = spec.get("template") or spec.get("podTemplate") or {}
        pod_spec = template.get("spec", {})
        containers = pod_spec.get("containers", [])
        if containers:
            container = containers[0]
            image_uri = container.get("image", "")
            entrypoint = container.get("command", [])
    elif hasattr(spec, "containers") and spec.containers:
        container = spec.containers[0]
        image_uri = container.image or ""
        entrypoint = container.command or []

    image_spec = None
    if not snapshot_id:
        image_spec = ImageSpec(uri=image_uri) if image_uri else ImageSpec(uri="unknown")
    platform_spec = _extract_platform_from_workload(workload)
    return Sandbox(
        id=sandbox_id,
        status=SandboxStatus(
            state=status_info["state"],
            reason=status_info["reason"],
            message=status_info["message"],
            last_transition_at=status_info["last_transition_at"],
        ),
        created_at=creation_timestamp,
        expires_at=expires_at,
        metadata=user_metadata if user_metadata else None,
        image=image_spec,
        snapshotId=snapshot_id,
        entrypoint=entrypoint,
        platform=platform_spec,
    )


def _get_field(obj: Any, dict_key: str, attr_name: str, default: Any = None) -> Any:
    """Read a field from either a raw dict (camelCase key) or a K8s model object (snake_case attr)."""
    if isinstance(obj, dict):
        return obj.get(dict_key, default)
    return getattr(obj, attr_name, default)


def _workload_pod_spec(workload: Any) -> Any:
    if isinstance(workload, dict):
        spec = workload.get("spec", {})
        return (
            spec.get("template", {}).get("spec")
            or spec.get("podTemplate", {}).get("spec")
            or {}
        )
    spec = getattr(workload, "spec", None)
    template = getattr(spec, "template", None)
    pod_template = getattr(spec, "pod_template", None)
    return (
        getattr(template, "spec", None)
        or getattr(pod_template, "spec", None)
        or {}
    )


def _non_empty_str(value: Any) -> Optional[str]:
    return value if isinstance(value, str) and value else None


def _extract_platform_from_workload(workload: Any) -> Optional[PlatformSpec]:
    pod_spec = _workload_pod_spec(workload)

    node_selector = (
        pod_spec.get("nodeSelector", {})
        if isinstance(pod_spec, dict)
        else getattr(pod_spec, "node_selector", {}) or {}
    )
    if not isinstance(node_selector, dict):
        return None

    affinity = _get_field(pod_spec, "affinity", "affinity")
    os_constraint = _non_empty_str(
        node_selector.get("kubernetes.io/os")
    ) or _extract_platform_value_from_affinity(affinity, "kubernetes.io/os")
    arch_constraint = _non_empty_str(
        node_selector.get("kubernetes.io/arch")
    ) or _extract_platform_value_from_affinity(affinity, "kubernetes.io/arch")

    if os_constraint and arch_constraint:
        return PlatformSpec(os=os_constraint, arch=arch_constraint)
    return None


def _required_node_selector_terms(affinity: Any) -> Any:
    if affinity is None:
        return None
    node_affinity = _get_field(affinity, "nodeAffinity", "node_affinity")
    if node_affinity is None:
        return None
    required = _get_field(
        node_affinity,
        "requiredDuringSchedulingIgnoredDuringExecution",
        "required_during_scheduling_ignored_during_execution",
    )
    if required is None:
        return None
    return _get_field(required, "nodeSelectorTerms", "node_selector_terms", [])


def _single_in_value(expr: Any) -> Optional[str]:
    operator = _get_field(expr, "operator", "operator")
    values = _get_field(expr, "values", "values", [])
    if operator != "In" or not isinstance(values, list) or len(values) != 1:
        return None
    return _non_empty_str(values[0])


def _term_platform_value(term: Any, key: str) -> Optional[str]:
    """Value pinned by the first expression on `key` in this term, or None when absent/ambiguous."""
    expressions = _get_field(term, "matchExpressions", "match_expressions", [])
    if not isinstance(expressions, list):
        return None
    for expr in expressions:
        if _get_field(expr, "key", "key") == key:
            return _single_in_value(expr)
    return None


def _extract_platform_value_from_affinity(
    affinity: Any,
    key: str,
) -> Optional[str]:
    terms = _required_node_selector_terms(affinity)
    if not isinstance(terms, list) or not terms:
        return None

    inferred: Optional[str] = None
    for term in terms:
        term_value = _term_platform_value(term, key)
        if term_value is None:
            return None
        if inferred is None:
            inferred = term_value
        elif inferred != term_value:
            return None
    return inferred
