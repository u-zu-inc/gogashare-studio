#!/usr/bin/env python3
"""Build Html2Exe release artifacts from source.

This is the single build entry point used both locally and by
GitHub Actions (.github/workflows/build.yml), so a release can be
reproduced outside CI with the same steps:

  1. Build the full-mode stub from app/assets/stub-src/ and place it
     at app/assets/stub.exe (embedded into the app; git-ignored).
  2. Run the i18n tests and go vet (GUI and CLI build tags).
  3. Generate Windows version resources (.syso) from
     app/versioninfo.gui.json / app/versioninfo.cli.json with
     goversioninfo (pinned in app/go.mod), stamping the version.
  4. Cross-build Html2Exe.exe (GUI) and html2exe-cli.exe (CLI)
     for Windows x64, injecting the version via -ldflags -X.
  5. Package dist/Html2Exe-<version>-windows-amd64.zip,
     dist/html2exe-skill.zip and dist/SHA256SUMS.txt.

Versioning: releases are tagged vMAJOR.MINOR.PATCH (SemVer). Pass
--version 1.2.3 (a leading "v" is accepted). Without --version this
is a development build: version string "dev", numeric file version
0.0.0.0.

Requires Go 1.26+ on PATH and Python 3. Works from Linux, macOS and
Windows (all Go builds are CGO_ENABLED=0 cross-builds).
"""

import argparse
import hashlib
import os
import re
import shutil
import subprocess
import sys
import tempfile
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
APP = ROOT / "app"
DIST = ROOT / "dist"

WIN_ENV = {"CGO_ENABLED": "0", "GOOS": "windows", "GOARCH": "amd64"}


def run(cmd, cwd=None, env_extra=None):
    env = dict(os.environ)
    if env_extra:
        env.update(env_extra)
    print("+", " ".join(str(c) for c in cmd), flush=True)
    subprocess.run([str(c) for c in cmd], cwd=cwd, env=env, check=True)


def parse_version(raw):
    """Return (display_version, (major, minor, patch, build))."""
    if not raw:
        return "dev", (0, 0, 0, 0)
    display = raw[1:] if raw.startswith("v") else raw
    m = re.match(r"^(\d+)\.(\d+)\.(\d+)(?:[-+].*)?$", display)
    if not m:
        sys.exit(f"version must look like 1.2.3 or v1.2.3, got: {raw!r}")
    return display, (int(m.group(1)), int(m.group(2)), int(m.group(3)), 0)


def build_stub():
    src = APP / "assets" / "stub-src"
    with tempfile.TemporaryDirectory(prefix="html2exe-stub-") as td:
        work = Path(td)
        shutil.copy2(src / "main.go", work / "main.go")
        shutil.copy2(src / "i18n.go", work / "i18n.go")
        shutil.copy2(src / "gomod.txt", work / "go.mod")
        # the standard icon, so a Full game without its own icon has one too
        (work / "icon.json").write_text("{}", encoding="utf-8")
        host = {k: v for k, v in os.environ.items()
                if k not in ("GOOS", "GOARCH")}
        subprocess.run(
            ["go", "run",
             "github.com/josephspurrier/goversioninfo/cmd/goversioninfo",
             "-64", "-icon", str(APP / "assets" / "default.ico"),
             "-o", str(work / "resource.syso"), str(work / "icon.json")],
            cwd=APP, env=host, check=True)
        run(
            ["go", "build", "-trimpath", "-buildvcs=false",
             "-ldflags", "-H windowsgui -s -w",
             "-o", APP / "assets" / "stub.exe", "."],
            cwd=work, env_extra=WIN_ENV,
        )


def test_and_vet():
    # Compile, then run: with "go test" a virus scanner on Windows can hold
    # the temporary test program and turn a passed test into exit code 1.
    with tempfile.TemporaryDirectory(prefix="html2exe-test-",
                                     ignore_cleanup_errors=True) as td:
        for i, pkg in enumerate([".", "./i18n/"]):
            if pkg == "." and os.name != "nt":
                continue  # the app package only runs on Windows
            exe = Path(td) / f"t{i}.exe"
            run(["go", "test", "-c", "-o", exe, pkg], cwd=APP)
            run([exe], cwd=APP / pkg)
    run(["go", "vet", ".", "./i18n/"], cwd=APP, env_extra=WIN_ENV)
    run(["go", "vet", "-tags", "cli", ".", "./i18n/"],
        cwd=APP, env_extra=WIN_ENV)


def gen_syso(json_name, display, numeric):
    """Generate app/resource.syso from a versioninfo JSON template."""
    major, minor, patch, build = numeric
    file_version = f"{major}.{minor}.{patch}.{build}"
    run(
        ["go", "run", "github.com/josephspurrier/goversioninfo/cmd/goversioninfo",
         "-64",
         "-o", "resource.syso",
         "-ver-major", major, "-ver-minor", minor,
         "-ver-patch", patch, "-ver-build", build,
         "-product-ver-major", major, "-product-ver-minor", minor,
         "-product-ver-patch", patch, "-product-ver-build", build,
         "-file-version", file_version,
         "-product-version", display,
         json_name],
        cwd=APP,
    )


def build_app(display, numeric):
    DIST.mkdir(exist_ok=True)
    syso = APP / "resource.syso"
    try:
        gen_syso("versioninfo.gui.json", display, numeric)
        run(
            ["go", "build", "-trimpath", "-buildvcs=false",
             "-ldflags", f"-H windowsgui -s -w -X main.version={display}",
             "-o", DIST / "Html2Exe.exe", "."],
            cwd=APP, env_extra=WIN_ENV,
        )
        gen_syso("versioninfo.cli.json", display, numeric)
        run(
            ["go", "build", "-trimpath", "-tags", "cli", "-buildvcs=false",
             "-ldflags", f"-s -w -X main.version={display}",
             "-o", DIST / "html2exe-cli.exe", "."],
            cwd=APP, env_extra=WIN_ENV,
        )
    finally:
        # The .syso is a generated binary resource; never leave it in
        # the tree (it is git-ignored, but keep the tree clean).
        syso.unlink(missing_ok=True)


def package(display):
    app_zip = DIST / f"Html2Exe-{display}-windows-amd64.zip"
    with zipfile.ZipFile(app_zip, "w", zipfile.ZIP_DEFLATED) as z:
        for name in ["Html2Exe.exe", "html2exe-cli.exe"]:
            z.write(DIST / name, name)
        for name in ["README.md", "README.ja.md", "LICENSE", "NOTICE"]:
            z.write(ROOT / name, name)
        z.write(APP / "assets/third-party-licenses.txt", "THIRD-PARTY-LICENSES.txt")

    skill_zip = DIST / "html2exe-skill.zip"
    skill_dir = ROOT / "skills" / "html2exe"
    with zipfile.ZipFile(skill_zip, "w", zipfile.ZIP_DEFLATED) as z:
        for path in sorted(skill_dir.rglob("*")):
            if path.is_file():
                z.write(path, Path("html2exe") / path.relative_to(skill_dir))

    sums = []
    for path in [app_zip, skill_zip, DIST / "Html2Exe.exe",
                  DIST / "html2exe-cli.exe"]:
        digest = hashlib.sha256(path.read_bytes()).hexdigest()
        sums.append(f"{digest}  {path.name}")
        print(f"{path.name}: {path.stat().st_size} bytes  sha256={digest}")
    (DIST / "SHA256SUMS.txt").write_text("\n".join(sums) + "\n",
                                         encoding="utf-8")


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--version", default="",
                    help="release version, e.g. 1.2.3 or v1.2.3 "
                         "(default: development build)")
    ap.add_argument("--skip-tests", action="store_true",
                    help="skip i18n tests and go vet")
    args = ap.parse_args()

    if shutil.which("go") is None:
        sys.exit("go not found on PATH (need Go 1.26+)")

    display, numeric = parse_version(args.version)
    print(f"Building Html2Exe {display} (file version "
          f"{'.'.join(str(n) for n in numeric)})")

    build_stub()
    if not args.skip_tests:
        test_and_vet()
    build_app(display, numeric)
    package(display)
    print(f"Done. Artifacts in {DIST}")


if __name__ == "__main__":
    main()
