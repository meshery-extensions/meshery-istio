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
        self.assertIs(workload["metadata"]["isNamespaced"], True)
        self.assertEqual(workload["metadata"]["dependsOn"], [namespace["displayName"]])
        self.assertEqual(workload["modelReference"]["name"], "kubernetes")
        self.assertEqual(
            workload["component"], {"kind": "Deployment", "version": "apps/v1"}
        )
        self.assertEqual(workload["configuration"]["spec"], deployment["spec"])
        self.assertEqual(workload["configuration"]["metadata"], deployment["metadata"])
        self.assertNotEqual(workload["id"], endpoint["id"])
        self.assertEqual(build_design("deploy", [deployment, service]), design)

    def test_scope_when_namespace_is_omitted(self):
        # Bookinfo relies on the default namespace for all three workload kinds.
        cases = [
            ("Service", "v1", True),
            ("ServiceAccount", "v1", True),
            ("Deployment", "apps/v1", True),
            ("ClusterRole", "rbac.authorization.k8s.io/v1", False),
            ("ClusterRoleBinding", "rbac.authorization.k8s.io/v1", False),
            ("CustomResourceDefinition", "apiextensions.k8s.io/v1", False),
            ("MutatingWebhookConfiguration", "admissionregistration.k8s.io/v1", False),
            (
                "ValidatingWebhookConfiguration",
                "admissionregistration.k8s.io/v1",
                False,
            ),
        ]
        for kind, version, namespaced in cases:
            with self.subTest(kind=kind):
                resource = {
                    "kind": kind,
                    "apiVersion": version,
                    "metadata": {"name": "example"},
                }
                namespace, item = build_design("deploy", [resource])["components"]
                self.assertIs(namespace["metadata"]["isNamespaced"], False)
                self.assertIs(item["metadata"]["isNamespaced"], namespaced)
                self.assertNotIn("namespace", item["configuration"]["metadata"])
                self.assertEqual(item["metadata"]["dependsOn"], [])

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
