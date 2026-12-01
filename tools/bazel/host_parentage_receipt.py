# Copyright (c) 2026 Datacosmos. Author: Marlon Costa.
# SPDX-License-Identifier: MIT
"""Verify the complete workspacesvc receipt without treating cache as execution."""

import argparse
from pathlib import Path
import time
import xml.etree.ElementTree as ET

from ci_analytics_extract import PARSE_DEADLINE_S, build_invocation

CASES = (
    "TestReapOrphanedServiceProcessesKillsPPID1CommandMatch",
    "TestReapOrphanedServiceProcessesSkipsNonMatches",
    "TestReapOrphanedServiceProcessesMatchesWhitespaceOnlyCommandArgs",
    "TestFindOrphanedServiceProcessesSkipsWhenSweeperIsInit",
    "TestLiveMatchingOrphansDropsIdentityMismatch",
    "TestProxyProcessStartReapsOrphanedDuplicates",
)


def verify(directory, label):
    invocation = build_invocation(
        "host-parentage", str(directory / "bep.json"), None,
        str(directory / "profile.json"), time.monotonic() + PARSE_DEADLINE_S,
    )
    if invocation is None or invocation["exit_code"] != 0 or invocation["bep_truncated"] or invocation["tests_truncated"]:
        raise ValueError("parentage Bazel invocation is missing, incomplete or failed")
    tests = invocation["tests"]
    if len(tests) != 1 or tests[0]["label"] != label:
        raise ValueError("parentage BEP does not cover exactly the required target")
    target = tests[0]
    if target["overall"] != "PASSED" or target["attempts"] != 1 or len(target["results"]) != 1:
        raise ValueError("parentage suite must pass in one complete attempt")
    result = target["results"][0]
    if result["status"] != "PASSED":
        raise ValueError("parentage test action did not pass")
    cached = target["cached"] > 0 or result["runner"] in {"local_cache", "disk_cache_hit", "remote_cache_hit"}
    if not cached and result["runner"] != "local":
        raise ValueError("parentage action was not executed locally")
    cases = list(ET.parse(directory / "test.xml").iter("testcase"))
    for name in CASES:
        matches = [case for case in cases if case.get("name") == name]
        if len(matches) != 1 or any(matches[0].find(tag) is not None for tag in ("skipped", "failure", "error")):
            raise ValueError(f"missing, skipped, duplicate or failed parentage case: {name}")
    return cached


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("label")
    args = parser.parse_args()
    cached = verify(args.directory, args.label)
    provenance = "cached evidence; no new topology execution" if cached else "executed locally"
    status = "REUSED" if cached else "PASS"
    for name in CASES:
        print(f"{status} {name} ({provenance})")
    return 1 if cached else 0


if __name__ == "__main__":
    raise SystemExit(main())
