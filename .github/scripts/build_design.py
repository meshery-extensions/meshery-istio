"""Build the design files consumed by the shared adapter workflow."""

import json
import sys
from itertools import chain
from uuid import NAMESPACE_URL, uuid5

# Cluster-scoped resources in the generated Istio manifests and samples.
# Namespaced resources may omit metadata.namespace to use the default.
CLUSTER_SCOPED_KINDS = {
    "Namespace",
    "ClusterRole",
    "ClusterRoleBinding",
    "CustomResourceDefinition",
    "MutatingWebhookConfiguration",
    "ValidatingWebhookConfiguration",
}


def build_design(name, manifests):
    # mesheryctl imports the file and also sends its original bytes to /deploy.
    # Both calls need the same non-empty, versioned component list.
    design_id = uuid5(NAMESPACE_URL, f"meshery-istio/{name}")
    components = []
    system = {
        "apiVersion": "v1",
        "kind": "Namespace",
        "metadata": {"name": "istio-system"},
    }
    for resource in chain([system], manifests):
        kind = resource["kind"]
        metadata = resource["metadata"]
        namespace = metadata.get("namespace", "")
        display_name = metadata["name"]
        components.append(
            {
                "id": str(uuid5(design_id, f"{kind}/{namespace}/{display_name}")),
                "displayName": display_name,
                "component": {"kind": kind, "version": resource["apiVersion"]},
                "modelReference": {"name": "kubernetes"},
                "metadata": {
                    "isNamespaced": kind not in CLUSTER_SCOPED_KINDS,
                    "dependsOn": ["istio-system"]
                    if namespace == "istio-system"
                    else [],
                },
                "configuration": {
                    key: value
                    for key, value in resource.items()
                    if key not in ("apiVersion", "kind", "status")
                },
            }
        )
    return {
        "id": str(design_id),
        "name": name,
        "version": "1.0.0",
        "schemaVersion": "designs.meshery.io/v1beta3",
        "components": components,
        "relationships": [],
    }


if __name__ == "__main__":
    design = build_design(sys.argv[1], (json.loads(line) for line in sys.stdin))
    deployments = {
        item["displayName"]
        for item in design["components"]
        if item["component"]["kind"] == "Deployment"
    }
    missing = set(sys.argv[2].split()) - deployments
    if missing:
        sys.exit(f"Missing deployments in {sys.argv[1]}: {sorted(missing)}")
    json.dump(design, sys.stdout)
