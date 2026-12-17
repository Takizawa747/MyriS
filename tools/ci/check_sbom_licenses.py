#!/usr/bin/env python3
"""Fail when a dependency that ships in the app has a license outside the allowlist.

Usage: check_sbom_licenses.py <cyclonedx.json>
"""
import json
import sys

# Permissive licenses that are fine to ship inside the APK.
ALLOWED = {
    "Apache-2.0",
    "MIT",
    "BSD-2-Clause",
    "BSD-3-Clause",
    "ISC",
    "Unicode-3.0",
    "Unicode-DFS-2016",
}


def licenses_of(component):
    found = []
    for entry in component.get("licenses", []):
        license_ = entry.get("license", {})
        found.append(license_.get("id") or license_.get("name") or entry.get("expression") or "UNKNOWN")
    return found or ["UNKNOWN"]


def main(path):
    with open(path, encoding="utf-8") as handle:
        bom = json.load(handle)

    components = bom.get("components", [])
    problems = []
    for component in components:
        offered = licenses_of(component)
        # With dual licensing, one allowed choice is enough.
        if not any(name in ALLOWED for name in offered):
            coordinates = ":".join(filter(None, [component.get("group"), component.get("name"), component.get("version")]))
            problems.append(f"{coordinates} -> {', '.join(offered)}")

    if problems:
        print("Dependencies with a license outside the allowlist:")
        for problem in problems:
            print(f"  {problem}")
        print("Review the license, then either remove the dependency or extend ALLOWED in this script.")
        return 1

    print(f"License check passed for {len(components)} components.")
    return 0


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1]))
