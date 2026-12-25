#!/usr/bin/env python3
"""Build every release file of Gogashare Studio and Html2Exe from source.

    python tools/build_release.py --version 1.2.3

Used the same way on a PC and in GitHub Actions. Result in dist/:

    GogashareStudio-<version>-Setup.exe           installer of the files in the next line
    GogashareStudio-<version>-windows-amd64.zip   Studio, CLI/MCP, component
    Html2Exe-<version>-windows-amd64.zip          Html2Exe alone (GUI, CLI)
    gogashare-studio-skill.zip, html2exe-skill.zip
    SHA256SUMS.txt

Html2Exe is built by its own script and Studio takes the finished
html2exe-cli.exe from it, so both zips contain the very same file.
--html2exe-version lets the two parts carry different versions.
--signed-dir DIR replaces the exes by signed copies of the same name before
packaging (for SignPath; nothing is sent from here). The installer is made
after that, from the signed files, and has to be signed in a second round.

Needs Go 1.26+ and Python 3.10+. Zips are reproducible: fixed order and
dates, no build paths in the exes (-trimpath).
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
STUDIO, H2E, DIST = ROOT / "studio", ROOT / "html2exe", ROOT / "dist"
LICENSES = H2E / "app/assets/third-party-licenses.txt"
ENV = dict(os.environ, CGO_ENABLED="0", GOOS="windows", GOARCH="amd64")
EXES = {"GogashareStudio.exe": ("gui", [], "-H windowsgui "),
        "gogashare-studio-cli.exe": ("cli", ["-tags", "cli"], "")}
OURS = [*EXES, "Html2Exe.exe", "html2exe-cli.exe", "uninstall.exe"]


def run(cmd, cwd, env=ENV):
    print("+", *cmd, flush=True)
    subprocess.run([str(c) for c in cmd], cwd=cwd, env=env, check=True)


def numbers(version):
    m = re.match(r"^(\d+)\.(\d+)\.(\d+)(?:[-+].*)?$", version)
    if version != "dev" and not m:
        sys.exit(f"version must look like 1.2.3: {version!r}")
    return m.groups() if m else ("0", "0", "0")


def test():
    for tags, pkg in (([], "."), (["-tags", "cli"], "."), (["-tags", "uninstaller"], "./setup")):
        run(["go", "vet", *tags, pkg], STUDIO)
        if os.name == "nt":
            with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as td:
                exe = Path(td) / "t.exe"
                run(["go", "test", *tags, "-c", "-o", exe, pkg], STUDIO)
                run([exe], STUDIO)


def build_exe(out, version, kind, tags, flags, pkg="."):
    n = numbers(version)
    syso = STUDIO / pkg / "resource.syso"
    host = {k: v for k, v in os.environ.items() if k not in ("GOOS", "GOARCH")}
    args = []
    for pre in ("-ver-", "-product-ver-"):
        for name, v in zip(("major", "minor", "patch", "build"), (*n, "0")):
            args += [pre + name, v]
    try:
        # goversioninfo is pinned in html2exe/app/go.mod
        run(["go", "run", "github.com/josephspurrier/goversioninfo/cmd/goversioninfo",
             "-64", "-o", syso, "-icon", STUDIO / "assets/gogashare-studio.ico",
             "-manifest", STUDIO / "app.manifest", *args,
             "-file-version", ".".join((*n, "0")), "-product-version", version,
             STUDIO / f"versioninfo.{kind}.json"], H2E / "app", host)
        run(["go", "build", *tags, "-trimpath", "-buildvcs=false", "-ldflags",
             f"{flags}-s -w -X main.version={version}", "-o", out, f"./{pkg}"], STUDIO)
    finally:
        syso.unlink(missing_ok=True)


def build_studio(version):
    for exe, (kind, tags, flags) in EXES.items():
        build_exe(DIST / exe, version, kind, tags, flags)
    build_exe(DIST / "uninstall.exe", version, "uninstall", ["-tags", "uninstaller"], "-H windowsgui ", "setup")


def build_setup(version, files):
    """The installer carries the files of the Studio zip and uninstall.exe."""
    out, payload = DIST / f"GogashareStudio-{version}-Setup.exe", STUDIO / "setup/payload.zip"
    try:
        pack(payload, [*files, (DIST / "uninstall.exe", "uninstall.exe")])
        build_exe(out, version, "setup", [], "-H windowsgui ", "setup")
    finally:
        payload.unlink(missing_ok=True)
    return out


def pack(name, files):
    """files: list of (path on disk, name in the zip)"""
    with zipfile.ZipFile(DIST / name, "w", zipfile.ZIP_DEFLATED, compresslevel=9) as z:
        for src, dst in sorted(files, key=lambda f: f[1]):
            info = zipfile.ZipInfo(dst, (2026, 1, 1, 0, 0, 0))
            info.compress_type, info.external_attr = zipfile.ZIP_DEFLATED, 0o644 << 16
            z.writestr(info, Path(src).read_bytes())
    return DIST / name


def tree(base, prefix):
    return [(p, f"{prefix}/{p.relative_to(base).as_posix()}") for p in base.rglob("*") if p.is_file()]


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--version", default="dev")
    ap.add_argument("--html2exe-version", default="")
    ap.add_argument("--signed-dir", default="")
    ap.add_argument("--package-only", action="store_true", help="only make the zips from the exes in dist/")
    a = ap.parse_args()
    version = a.version.removeprefix("v")
    h2e_version = (a.html2exe_version or version).removeprefix("v")
    numbers(version), numbers(h2e_version)
    DIST.mkdir(exist_ok=True)
    if not a.package_only:
        run([sys.executable, H2E / "tools/build_release.py",
             *([] if h2e_version == "dev" else ["--version", h2e_version])], H2E, dict(os.environ))
        for exe in ("Html2Exe.exe", "html2exe-cli.exe"):
            shutil.copy2(H2E / "dist" / exe, DIST / exe)
        test()
        build_studio(version)
    if a.signed_dir:
        for exe in OURS:
            shutil.copy2(Path(a.signed_dir) / exe, DIST / exe)

    studio = ([(DIST / e, e) for e in (*EXES, "html2exe-cli.exe")]
              + [(STUDIO / f, f) for f in ("README.md", "README.ja.md", "PRIVACY.md", "NOTICE", "docs/SECURITY.md")]
              + [(LICENSES, "THIRD-PARTY-LICENSES.txt"), (ROOT / "LICENSE", "LICENSE"), (H2E / "NOTICE", "NOTICE-Html2Exe.txt")]
              + tree(STUDIO / "skills", "skills"))
    made = [
        build_setup(version, studio),
        pack(f"GogashareStudio-{version}-windows-amd64.zip", studio),
        pack(f"Html2Exe-{h2e_version}-windows-amd64.zip",
             [(DIST / e, e) for e in ("Html2Exe.exe", "html2exe-cli.exe")]
             + [(H2E / f, f) for f in ("README.md", "README.ja.md", "PRIVACY.md", "LICENSE", "NOTICE")] + [(LICENSES, "THIRD-PARTY-LICENSES.txt")]),
        pack("gogashare-studio-skill.zip", tree(STUDIO / "skills/gogashare-studio", "gogashare-studio")),
        pack("html2exe-skill.zip", tree(H2E / "skills/html2exe", "html2exe")),
    ]
    sums = [f"{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.name}" for p in [*made, *(DIST / e for e in OURS)]]
    (DIST / "SHA256SUMS.txt").write_text("\n".join(sums) + "\n", encoding="utf-8", newline="\n")
    print("\n".join(sums))


if __name__ == "__main__":
    main()
