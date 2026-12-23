"""Regression tests for the Debian release build."""

import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from tasks import build  # noqa: E402


class DebianDashboardTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.bundle = self.root / "internal/dashboard/dist"
        self.bundle.mkdir(parents=True)
        (self.bundle / "placeholder.html").write_text("placeholder")

    def test_dashboard_synced_before_each_package(self):
        dist = self.root / "dashboard/dist"
        dist.mkdir(parents=True)
        (dist / "index.html").write_text("dashboard")
        (dist / "app.js").write_text("app")
        architectures = []

        def package(command, cwd):
            self.assertEqual(cwd, self.root)
            self.assertEqual((self.bundle / "index.html").read_text(), "dashboard")
            self.assertEqual((self.bundle / "app.js").read_text(), "app")
            architectures.append(command[-1])

        with mock.patch.object(build, "run", side_effect=package):
            build.build_debs(self.root, "bash")
        self.assertCountEqual(architectures, ["arm64", "armhf", "amd64"])

    def test_packager_rejects_placeholder_only(self):
        bash = build.find_bash()
        if not bash:
            self.skipTest("bash unavailable")
        script = Path(__file__).resolve().parents[1] / "build-deb.sh"
        result = subprocess.run([bash, str(script), "--version", "1.0.0"],
                                cwd=self.root, capture_output=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn(b"Missing dashboard index.html", result.stderr)
