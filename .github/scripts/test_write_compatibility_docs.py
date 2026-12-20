import json
import tempfile
import unittest
from pathlib import Path

from write_compatibility_docs import write_reports


class CompatibilityDocsTests(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.root = Path(work.name)
        self.results = self.root / "results"
        self.docs = self.root / "docs"

    def report(self, scenario, version, *, resources, actual_version=None):
        directory = self.results / f"istio-{scenario}-data.json-{version}"
        directory.mkdir(parents=True)
        document = {
            "metadata": {
                "runon": "Thu Dec  3 07:00:00 UTC 2026",
                "k8s_version": actual_version or version,
                "adapter_version": "edge",
                "meshery-server-version": "v0.8.0",
                "service_mesh_version": "1.25.0",
            },
            "resources_status": resources,
            "overall-status": "failing"
            if "Not Running" in resources.values()
            else "passing",
        }
        (directory / "data.json").write_text(json.dumps(document), encoding="utf-8")

    def test_writes_separate_pages_for_each_scenario_and_version(self):
        resources = {
            "install": {"pod/istiod": "Running"},
            "addon": {"pod/grafana": "Not Running"},
            "sample-app": {"pod/details": "Running"},
        }
        expected = set()
        for scenario, statuses in resources.items():
            for version in ("v1.31.4", "v1.32.0"):
                self.report(scenario, version, resources=statuses)
                expected.add(f"123-1-istio-{scenario}-{version}.md")

        write_reports(self.results, self.docs, "123-1")

        self.assertEqual({page.name for page in self.docs.iterdir()}, expected)
        addon = (self.docs / "123-1-istio-addon-v1.32.0.md").read_text(encoding="utf-8")
        self.assertIn('timestamp: "2026-12-03 07:00:00 UTC Thu"', addon)
        self.assertIn('k8s-version: "v1.32.0"', addon)
        self.assertIn('"pod/grafana-addon": "Not Running"', addon)
        self.assertIn('overall-status: "failing"', addon)

    def test_does_not_silently_publish_when_no_reports_exist(self):
        with self.assertRaisesRegex(ValueError, "No versioned Istio test reports"):
            write_reports(self.results, self.docs, "123-1")

    def test_rejects_artifact_with_mismatched_metadata(self):
        self.report(
            "install",
            "v1.31.4",
            actual_version="v1.32.0",
            resources={"pod/istiod": "Running"},
        )
        with self.assertRaisesRegex(ValueError, "does not match its artifact"):
            write_reports(self.results, self.docs, "123-1")
