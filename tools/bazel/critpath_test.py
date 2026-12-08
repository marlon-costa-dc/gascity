# Copyright (c) 2026 Gas City Contributors
# SPDX-License-Identifier: MIT
"""CLI contracts; native Bazel INFO oracles are recorded in PR #45, receipt 7252355606."""

import json
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import unittest

SCRIPT = Path(__file__).with_name("critpath.py")


class CritpathTest(unittest.TestCase):
    def run_report(self, events, *args):
        return self.run_reports([events], *args)

    def run_reports(self, profiles, *args):
        with tempfile.TemporaryDirectory() as tmp:
            paths = []
            for i, events in enumerate(profiles):
                path = Path(tmp) / f"profile-{i}.json"
                path.write_text(json.dumps({"traceEvents": events}), encoding="utf-8")
                paths.append(str(path))
            return subprocess.run(
                [sys.executable, str(SCRIPT), *paths, "--tier", "T2", *args],
                capture_output=True, text=True, check=False,
            )

    def assert_metric(self, output, label, expected):
        match = re.search(rf"(?m)^\[T2\] {re.escape(label)}\s+([\d.]+)s", output)
        self.assertIsNotNone(match, output)
        self.assertEqual(float(match[1]), expected, output)

    def test_components_categories_and_wall_budget(self):
        events = [
            {"name": "Launch Blaze", "ts": -1000000, "dur": 1000000},
            {"name": "buildTargets", "ts": 2000000, "dur": 5000000},
            {"cat": "critical path component", "name": "action 'compile'", "ts": 2100000, "dur": 2300000},
            {"cat": "critical path component", "name": "action 'link'", "ts": 4400000, "dur": 1100000},
            {"cat": "critical path component", "name": "action 'copy'", "ts": 5500000, "dur": 400000},
            {"cat": "critical path component", "name": "action 'test'", "ts": 5900000, "dur": 1000000},
            {"cat": "critical path component detail", "name": "other", "ts": 3000000, "dur": 1500000},
            {"name": "Finishing", "ts": 7000000},
        ]
        for args, code in (((), 0), (("--budget", "7"), 1), (("--budget", "8"), 0)):
            with self.subTest(args=args):
                result = self.run_report(events, *args)
                self.assertEqual(result.returncode, code, result.stderr)
                self.assert_metric(result.stdout, "critical path", 4.8)
                self.assert_metric(result.stdout, "gap", 0.2)
                self.assert_metric(result.stdout, "wall clock", 8.0)
                if args:
                    self.assertIn("BUDGET: FAIL" if code else "BUDGET: pass", result.stdout)

    def test_subsecond_path_retains_its_largest_component(self):
        events = [
            {"name": "buildTargets", "dur": 700000, "ts": 1},
            {"cat": "critical path component", "name": "action 'compile'", "dur": 400000, "ts": 2},
            {"cat": "critical path component", "name": "action 'link'", "dur": 300000, "ts": 400002},
            {"name": "Finishing", "ts": 700001},
        ]
        result = self.run_report(events)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assert_metric(result.stdout, "critical path", 0.7)
        self.assert_metric(result.stdout, "gap", 0.0)
        self.assertIn("NEXT: attack action 'compile'", result.stdout)

    def test_budget_covers_build_when_timestamp_span_is_shorter(self):
        events = [
            {"name": "buildTargets", "ts": 1000000, "dur": 5000000},
            {"cat": "critical path component", "name": "action 'compile'", "ts": 1000000, "dur": 3000000},
            {"cat": "critical path component", "name": "action 'link'", "ts": 4000000, "dur": 1000000},
        ]
        for budget, code in (("4", 1), ("5", 0)):
            with self.subTest(budget=budget):
                result = self.run_report(events, "--budget", budget)
                self.assertEqual(result.returncode, code, result.stderr)
                self.assertIn("BUDGET: FAIL" if code else "BUDGET: pass", result.stdout)

    def test_sequential_phases_sum_each_gate_once(self):
        profiles = [
            [
                {"name": "buildTargets", "ts": 1000000, "dur": 6000000},
                {"cat": "critical path component", "name": "compile", "ts": 1000000, "dur": 2000000},
                {"name": "Finishing", "ts": 3000000},
            ],
            [
                {"name": "buildTargets", "ts": 1000000, "dur": 2000000},
                {"cat": "critical path component", "name": "test", "ts": 1000000, "dur": 1000000},
                {"name": "Finishing", "ts": 6000000},
            ],
        ]
        for budget, code in (("10", 1), ("11", 0)):
            with self.subTest(budget=budget):
                result = self.run_reports(profiles, "--budget", budget)
                self.assertEqual(result.returncode, code, result.stderr)
                self.assert_metric(result.stdout, "elapsed", 8.0)
                self.assert_metric(result.stdout, "wall clock", 7.0)
                self.assert_metric(result.stdout, "critical path", 3.0)
                self.assertIn("11.0s", result.stdout)


if __name__ == "__main__":
    unittest.main()
