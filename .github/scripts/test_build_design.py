import json
import unittest
from pathlib import Path
from subprocess import run
from sys import executable

from build_design import build_design


class BuildDesignTests(unittest.TestCase):
    def test_design_preserves_resource_identity_and_configuration(self):
        deployment = {
            "kind": "Deployment",
            "apiVersion": "apps/v1",
            "metadata": {"name": "istiod", "namespace": "istio-system"},
            "spec": {"replicas": 1},
        }
        service = {**deployment, "kind": "Service", "apiVersion": "v1"}
        design = build_design("deploy", [deployment, service])
        self.assertEqual(design["schemaVersion"], "designs.meshery.io/v1beta3")
        namespace, workload, endpoint = design["components"]
        self.assertEqual(namespace["component"]["kind"], "Namespace")
        self.assertEqual(workload["metadata"]["dependsOn"], [namespace["displayName"]])
        self.assertEqual(workload["modelReference"]["name"], "kubernetes")
        self.assertEqual(
            workload["component"], {"kind": "Deployment", "version": "apps/v1"}
        )
        self.assertEqual(workload["configuration"]["spec"], deployment["spec"])
        self.assertEqual(workload["configuration"]["metadata"], deployment["metadata"])
        self.assertNotEqual(workload["id"], endpoint["id"])
        self.assertEqual(build_design("deploy", [deployment, service]), design)

    def test_rejects_missing_workload_before_upload(self):
        result = run(
            [
                executable,
                Path(__file__).with_name("build_design.py"),
                "deploy",
                "istiod",
            ],
            input=json.dumps(
                {"kind": "Service", "apiVersion": "v1", "metadata": {"name": "istiod"}}
            ),
            capture_output=True,
            text=True,
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Missing deployments", result.stderr)
        self.assertEqual(result.stdout, "")
