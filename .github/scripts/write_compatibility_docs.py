import argparse
import json
import re
from datetime import datetime
from pathlib import Path


ARTIFACT = re.compile(r"istio-(install|addon|sample-app)-data\.json-(v[\w.-]+)")
ADDON_LABELS = {
    "pod/grafana": "pod/grafana-addon",
    "pod/prometheus": "pod/prometheus-addon",
}


def write_reports(results_dir, docs_dir, run_key):
    reports = sorted(results_dir.glob("istio-*-data.json-v*/data.json"))
    if not reports:
        raise ValueError("No versioned Istio test reports were downloaded")

    docs_dir.mkdir(parents=True, exist_ok=True)
    for report in reports:
        artifact = ARTIFACT.fullmatch(report.parent.name)
        if artifact is None:
            raise ValueError(f"Unexpected Istio artifact: {report.parent.name}")
        scenario, version = artifact.groups()
        data = json.loads(report.read_text(encoding="utf-8"))
        metadata = data["metadata"]
        if metadata["k8s_version"] != version:
            raise ValueError(
                f"Kubernetes version in {report} does not match its artifact"
            )

        timestamp = datetime.strptime(metadata["runon"], "%a %b %d %H:%M:%S %Z %Y")
        fields = {
            "timestamp": timestamp.strftime("%Y-%m-%d %H:%M:%S UTC %a"),
            "meshery-component": "meshery-istio",
            "meshery-component-version": metadata["adapter_version"],
            "meshery-server-version": metadata["meshery-server-version"],
            "k8s-distro": "minikube",
            "k8s-version": version,
            "service-mesh": "istio",
            "service-mesh-version": metadata["service_mesh_version"],
        }
        lines = ["---"] + [
            f"{key}: {json.dumps(value)}" for key, value in fields.items()
        ]
        lines.append("tests:")
        for name, status in data["resources_status"].items():
            label = ADDON_LABELS.get(name, name) if scenario == "addon" else name
            lines.append(f"  {json.dumps(label)}: {json.dumps(status)}")
        lines.extend(
            [f"overall-status: {json.dumps(data['overall-status'])}", "---", ""]
        )
        page = docs_dir / f"{run_key}-istio-{scenario}-{version}.md"
        page.write_text("\n".join(lines), encoding="utf-8", newline="\n")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("results_dir", type=Path)
    parser.add_argument("docs_dir", type=Path)
    parser.add_argument("run_key")
    options = parser.parse_args()
    write_reports(options.results_dir, options.docs_dir, options.run_key)
