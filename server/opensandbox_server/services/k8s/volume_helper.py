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

"""
Volume helper utilities for Kubernetes pod specs.
"""

import logging
from typing import Any, Dict, List

from opensandbox_server.api.schema import Volume

logger = logging.getLogger(__name__)


def _build_volume_mount(volume_name: str, vol: Volume) -> Dict[str, Any]:
    mount: Dict[str, Any] = {
        "name": volume_name,
        "mountPath": vol.mount_path,
        "readOnly": vol.read_only,
    }
    if vol.sub_path:
        mount["subPath"] = vol.sub_path
    return mount


def _apply_pvc_volume(
    vol: Volume,
    pvc_claim_name: str,
    pod_volumes: List[Dict[str, Any]],
    mounts: List[Dict[str, Any]],
    pvc_to_volume_name: Dict[str, str],
    existing_volume_names: set,
) -> None:
    vol_name = vol.name

    if pvc_claim_name not in pvc_to_volume_name:
        pod_volumes.append({
            "name": vol_name,
            "persistentVolumeClaim": {
                "claimName": pvc_claim_name,
            },
        })
        pvc_to_volume_name[pvc_claim_name] = vol_name
        existing_volume_names.add(vol_name)

    mounts.append(_build_volume_mount(pvc_to_volume_name[pvc_claim_name], vol))

    logger.info(
        f"Added PVC volume '{vol_name}' (claim: {pvc_claim_name}) mounted at '{vol.mount_path}' for sandbox"
    )


def _apply_host_volume(
    vol: Volume,
    host_path: str,
    pod_volumes: List[Dict[str, Any]],
    mounts: List[Dict[str, Any]],
) -> None:
    vol_name = vol.name

    pod_volumes.append({
        "name": vol_name,
        "hostPath": {
            "path": host_path,
            "type": "DirectoryOrCreate",
        },
    })

    mounts.append(_build_volume_mount(vol_name, vol))

    logger.info(
        f"Added hostPath volume '{vol_name}' (path: {host_path}) mounted at '{vol.mount_path}' for sandbox"
    )


def apply_volumes_to_pod_spec(
    pod_spec: Dict[str, Any],
    volumes: List[Volume],
) -> None:
    """Apply user-specified volumes to a pod spec in-place."""
    containers = pod_spec.get("containers", [])
    if not containers:
        logger.warning("No containers in pod spec, skipping volume mounts")
        return

    main_container = containers[0]
    mounts = main_container.get("volumeMounts", [])
    pod_volumes = pod_spec.get("volumes", [])

    existing_volume_names = {v.get("name") for v in pod_volumes if isinstance(v, dict)}
    pvc_to_volume_name: Dict[str, str] = {}

    for vol in volumes:
        vol_name = vol.name

        if vol_name in existing_volume_names:
            raise ValueError(
                f"Volume name '{vol_name}' conflicts with an internal volume. "
                "Please use a different volume name."
            )

        if vol.pvc is not None:
            _apply_pvc_volume(vol, vol.pvc.claim_name, pod_volumes, mounts, pvc_to_volume_name, existing_volume_names)
        elif vol.host is not None:
            _apply_host_volume(vol, vol.host.path, pod_volumes, mounts)
        else:
            raise ValueError(
                f"Volume '{vol_name}' has no supported backend specified. "
                "Supported backends: pvc, host"
            )

    pod_spec["volumes"] = pod_volumes
    main_container["volumeMounts"] = mounts
