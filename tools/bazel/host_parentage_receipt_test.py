# Copyright (c) 2026 Datacosmos. Author: Marlon Costa.
# SPDX-License-Identifier: MIT
"""Receipt boundary exercised through the real BEP parser and native fixtures."""

from contextlib import redirect_stdout
from io import StringIO
import json
from pathlib import Path
import shutil
import tempfile
import unittest
from unittest.mock import patch

from host_parentage_receipt import CASES, main, verify

REAL = Path(__file__).with_name("testdata") / "ci_analytics" / "real"
LABEL = "//:pass_test"


class HostParentageReceiptTest(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary.cleanup)
        self.directory = Path(self.temporary.name)
        self.cases = [f'<testcase name="{name}"/>' for name in CASES]
        self.write_xml()
        shutil.copyfile(REAL / "cold-profile.json", self.directory / "profile.json")
        self.write_bep("cold-bep.json")

    def write_bep(self, fixture):
        # Replay the native pass_test rows. The original run also contains
        # unrelated failing tests; this one-target fixture has a successful
        # finish. It tests parsing/classification, not a real parentage run.
        rows = []
        for line in (REAL / fixture).read_text().splitlines():
            event = json.loads(line)
            ident = event["id"]
            if "testResult" in ident or "testSummary" in ident:
                if next(iter(ident.values())).get("label") != LABEL:
                    continue
            if "finished" in event:
                event["finished"]["exitCode"] = {"name": "SUCCESS", "code": 0}
            rows.append(event)
        self.directory.joinpath("bep.json").write_text(
            "".join(json.dumps(event) + "\n" for event in rows)
        )

    def write_xml(self):
        self.directory.joinpath("test.xml").write_text("<testsuite>" + "".join(self.cases) + "</testsuite>")

    def test_native_local_and_disk_cache_receipts_are_distinct(self):
        self.assertFalse(verify(self.directory, LABEL))
        output = StringIO()
        argv = ["host_parentage_receipt.py", str(self.directory), LABEL]
        with patch("sys.argv", argv), redirect_stdout(output):
            self.assertEqual(main(), 0)
        self.assertIn("PASS ", output.getvalue())
        self.assertNotIn("REUSED ", output.getvalue())
        self.write_bep("postclean-bep.json")
        self.assertTrue(verify(self.directory, LABEL))
        output = StringIO()
        with patch("sys.argv", argv), redirect_stdout(output):
            self.assertEqual(main(), 1)
        self.assertIn("REUSED ", output.getvalue())
        self.assertIn("cached evidence; no new topology execution", output.getvalue())
        self.assertNotIn("PASS ", output.getvalue())

    def test_missing_skipped_failed_and_duplicate_cases_are_rejected(self):
        complete = list(self.cases)
        for replacement in ([], [f'<testcase name="{CASES[0]}"><skipped/></testcase>'],
                            [f'<testcase name="{CASES[0]}"><failure/></testcase>'], complete[:1] * 2):
            with self.subTest(replacement=replacement):
                self.cases = replacement + complete[1:]
                self.write_xml()
                with self.assertRaises(ValueError):
                    verify(self.directory, LABEL)

    def test_wrong_target_cannot_reuse_a_passing_xml(self):
        with self.assertRaises(ValueError):
            verify(self.directory, "//other:other_test")

    def test_native_failed_run_cannot_reuse_a_passing_xml(self):
        shutil.copyfile(REAL / "cold-bep.json", self.directory / "bep.json")
        with self.assertRaises(ValueError):
            verify(self.directory, LABEL)

    def test_truncated_receipt_cannot_reuse_a_passing_xml(self):
        with self.directory.joinpath("bep.json").open("a") as output:
            output.write("{truncated\n")
        with self.assertRaises(ValueError):
            verify(self.directory, LABEL)


if __name__ == "__main__":
    unittest.main()
