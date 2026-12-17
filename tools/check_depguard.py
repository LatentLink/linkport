#!/usr/bin/env python3
"""Smoke-test depguard architecture rules against temporary fixtures."""

from __future__ import annotations

import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
LINT = ROOT / ".bin" / "golangci-lint"


def run_lint(pkg: str) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        [str(LINT), "run", f"./{pkg}"],
        cwd=ROOT,
        text=True,
        capture_output=True,
    )


def check_case(relpath: str, content: str, expect_fail: bool, needle: str) -> bool:
    path = ROOT / relpath
    path.parent.mkdir(parents=True, exist_ok=True)
    existed = path.exists()
    old = path.read_text(encoding="utf-8") if existed else None
    try:
        path.write_text(content, encoding="utf-8")
        pkg = Path(relpath).parent.as_posix()
        proc = run_lint(pkg)
        output = proc.stdout + proc.stderr
        if expect_fail:
            ok = proc.returncode != 0 and needle in output
        else:
            ok = proc.returncode == 0
        if not ok:
            print(f"FAILED smoke case: {relpath} expect_fail={expect_fail}")
            print(output)
        else:
            print(f"ok: {relpath} (expect_fail={expect_fail})")
        return ok
    finally:
        if existed and old is not None:
            path.write_text(old, encoding="utf-8")
        else:
            path.unlink(missing_ok=True)


def main() -> int:
    if not LINT.exists():
        print(f"missing {LINT}; run `task tools` first", file=sys.stderr)
        return 1

    cases = [
        (
            "contract/zz_depguard_smoke_tmp.go",
            'package contract\n\nimport _ "github.com/santhosh-tekuri/jsonschema/v6"\n',
            True,
            "depguard",
        ),
        (
            "contract/zz_depguard_smoke_tmp_test.go",
            'package contract_test\n\nimport (\n\t"testing"\n\n\t_ "github.com/LatentLink/linkport/testkit"\n)\n\nfunc TestSmoke(*testing.T) {}\n',
            False,
            "",
        ),
        (
            "contract/schema/zz_depguard_smoke_tmp_test.go",
            'package schema_test\n\nimport (\n\t"testing"\n\n\t_ "github.com/LatentLink/linkport/testkit"\n)\n\nfunc TestSmoke(*testing.T) {}\n',
            False,
            "",
        ),
        (
            "ports/zz_depguard_smoke_tmp.go",
            'package ports\n\nimport _ "github.com/santhosh-tekuri/jsonschema/v6"\n',
            True,
            "depguard",
        ),
        (
            "conformance/harnessports/zz_depguard_smoke_tmp.go",
            'package harnessports\n\nimport _ "github.com/LatentLink/linkport/ports"\n',
            True,
            "depguard",
        ),
        (
            "conformance/harnessports/zz_depguard_smoke_tmp_test.go",
            'package harnessports_test\n\nimport (\n\t"testing"\n\n\t_ "github.com/LatentLink/linkport/testkit"\n)\n\nfunc TestSmoke(*testing.T) {}\n',
            False,
            "",
        ),
        (
            "conformance/zz_depguard_smoke_tmp.go",
            'package conformance\n\nimport _ "github.com/LatentLink/linkport/testkit"\n',
            True,
            "depguard",
        ),
        (
            "conformance/zz_depguard_smoke_testdriver_tmp.go",
            'package conformance\n\nimport _ "github.com/LatentLink/linkport/adapters/driving/testdriver"\n',
            True,
            "depguard",
        ),
        (
            "conformance/zz_depguard_smoke_endpoint_tmp.go",
            'package conformance\n\nimport _ "github.com/LatentLink/linkport/endpoint"\n',
            True,
            "depguard",
        ),
        (
            "conformance/zz_depguard_smoke_tmp_test.go",
            'package conformance\n\nimport (\n\t"testing"\n\n\t_ "github.com/LatentLink/linkport/domainprofiles"\n\t_ "github.com/LatentLink/linkport/testkit"\n)\n\nfunc TestSmoke(*testing.T) {}\n',
            False,
            "",
        ),
        (
            "conformance/zz_depguard_smoke_testdriver_tmp_test.go",
            'package conformance_test\n\nimport (\n\t"testing"\n\n\t_ "github.com/LatentLink/linkport/adapters/driving/testdriver"\n)\n\nfunc TestSmoke(*testing.T) {}\n',
            False,
            "",
        ),
        (
            "conformance/zz_depguard_smoke_endpoint_tmp_test.go",
            'package conformance_test\n\nimport (\n\t"testing"\n\n\t_ "github.com/LatentLink/linkport/endpoint"\n)\n\nfunc TestSmoke(*testing.T) {}\n',
            False,
            "",
        ),
        (
            "conformance/zz_depguard_smoke_reference_adapters_tmp_test.go",
            'package conformance_test\n\nimport (\n\t"testing"\n\n\t_ "github.com/LatentLink/linkport/adapters/driven/action"\n\t_ "github.com/LatentLink/linkport/adapters/driven/audit"\n\t_ "github.com/LatentLink/linkport/adapters/driven/inference/closedshallow"\n\t_ "github.com/LatentLink/linkport/adapters/driven/inference/opendeep"\n\t_ "github.com/LatentLink/linkport/adapters/driven/link"\n\t_ "github.com/LatentLink/linkport/adapters/driven/observation"\n\t_ "github.com/LatentLink/linkport/adapters/driven/policy"\n\t_ "github.com/LatentLink/linkport/adapters/driven/simulation"\n\t_ "github.com/LatentLink/linkport/adapters/driven/trust"\n\t_ "github.com/LatentLink/linkport/adapters/driving/inproc"\n)\n\nfunc TestSmoke(*testing.T) {}\n',
            False,
            "",
        ),
        (
            "adapters/driven/zz_depguard_smoke_tmp.go",
            'package driven\n\nimport _ "github.com/LatentLink/linkport/endpoint"\n',
            True,
            "depguard",
        ),
        (
            "adapters/driven/zz_depguard_smoke_thirdparty_tmp.go",
            'package driven\n\nimport "github.com/santhosh-tekuri/jsonschema/v6"\n\nvar _ = jsonschema.NewCompiler\n',
            False,
            "",
        ),
        (
            "adapters/driven/zz_depguard_smoke_tmp_test.go",
            'package driven_test\n\nimport (\n\t"testing"\n\n\t_ "github.com/LatentLink/linkport/adapters/driven"\n\t_ "github.com/LatentLink/linkport/testkit"\n)\n\nfunc TestSmoke(*testing.T) {}\n',
            False,
            "",
        ),
        (
            "adapters/driven/simulation/zz_depguard_smoke_tmp.go",
            'package simulation\n\nimport _ "github.com/LatentLink/linkport/testkit"\n',
            True,
            "depguard",
        ),
        (
            "adapters/driven/simulation/zz_depguard_smoke_tmp_test.go",
            'package simulation_test\n\nimport (\n\t"testing"\n\n\t_ "github.com/LatentLink/linkport/adapters/driven/simulation"\n\t_ "github.com/LatentLink/linkport/testkit"\n)\n\nfunc TestSmoke(*testing.T) {}\n',
            False,
            "",
        ),
        (
            "endpoint/zz_depguard_smoke_tmp.go",
            'package endpoint\n\nimport _ "github.com/LatentLink/linkport/testkit"\n',
            True,
            "depguard",
        ),
        (
            "endpoint/zz_depguard_smoke_mock_tmp.go",
            'package endpoint\n\nimport _ "github.com/LatentLink/linkport/adapters/driven/mock"\n',
            True,
            "depguard",
        ),
        (
            "endpoint/zz_depguard_smoke_tmp_test.go",
            'package endpoint_test\n\nimport (\n\t"testing"\n\n\t_ "github.com/LatentLink/linkport/testkit"\n)\n\nfunc TestSmoke(*testing.T) {}\n',
            False,
            "",
        ),
        (
            "endpoint/zz_depguard_smoke_mock_tmp_test.go",
            'package endpoint_test\n\nimport (\n\t"testing"\n\n\t_ "github.com/LatentLink/linkport/adapters/driven/mock"\n)\n\nfunc TestSmoke(*testing.T) {}\n',
            False,
            "",
        ),
        (
            "domainprofiles/zz_depguard_smoke_tmp.go",
            'package domainprofiles\n\nimport _ "github.com/LatentLink/linkport/testkit"\n',
            True,
            "depguard",
        ),
        (
            "domainprofiles/zz_depguard_smoke_tmp_test.go",
            'package domainprofiles_test\n\nimport (\n\t"testing"\n\n\t_ "github.com/LatentLink/linkport/testkit"\n)\n\nfunc TestSmoke(*testing.T) {}\n',
            False,
            "",
        ),
        (
            "testkit/zz_depguard_smoke_tmp.go",
            'package testkit\n\nimport _ "github.com/LatentLink/linkport/endpoint"\n',
            True,
            "depguard",
        ),
        (
            "testkit/zz_depguard_smoke_tmp_test.go",
            'package testkit_test\n\nimport (\n\t"testing"\n\n\t_ "github.com/LatentLink/linkport/testkit"\n)\n\nfunc TestSmoke(*testing.T) {}\n',
            False,
            "",
        ),
        (
            "tools/zz_depguard_smoke_tmp.go",
            'package tools\n\nimport _ "github.com/LatentLink/linkport/endpoint"\n',
            True,
            "depguard",
        ),
        (
            "cmd/linkport-conformance/zz_depguard_smoke_tmp_test.go",
            'package main\n\nimport (\n\t"testing"\n\n\t_ "github.com/santhosh-tekuri/jsonschema/v6"\n)\n\nfunc TestSmoke(*testing.T) {}\n',
            True,
            "depguard",
        ),
    ]
    ok = all(check_case(*c) for c in cases)
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
