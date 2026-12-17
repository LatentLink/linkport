#!/usr/bin/env python3
"""Run go generate and fail if generated/schema trees change."""

from __future__ import annotations

import hashlib
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
TRACKED_DIRS = ("contract", "schemas")


def snapshot() -> dict[str, str]:
    result: dict[str, str] = {}
    for dirname in TRACKED_DIRS:
        base = ROOT / dirname
        if not base.exists():
            continue
        for path in sorted(base.rglob("*")):
            if not path.is_file():
                continue
            rel = str(path.relative_to(ROOT))
            result[rel] = hashlib.sha256(path.read_bytes()).hexdigest()
    return result


def main() -> int:
    before = snapshot()
    proc = subprocess.run(["go", "generate", "./..."], cwd=ROOT)
    if proc.returncode != 0:
        return proc.returncode
    after = snapshot()

    changed = sorted(
        path
        for path in set(before) | set(after)
        if before.get(path) != after.get(path)
    )
    if changed:
        print("Generated/schema drift detected in:")
        for path in changed:
            print(f"  {path}")
        return 1
    print("Generated/schema drift check OK")
    return 0


if __name__ == "__main__":
    sys.exit(main())
