#!/usr/bin/env python3
"""Make the Microsoft Store package (MSIX) from the exes in dist/.

    python tools/build_release.py --version 1.2.3
    python tools/build_msix.py --version 1.2.3 --sdk DIR

DIR holds makeappx.exe and makepri.exe (Windows SDK, or bin/<version>/x64 of
the NuGet package Microsoft.Windows.SDK.BuildTools). Windows only.

The package is not signed: the Store signs it after its review. Without the
identity from Partner Center the file is only good for tests. The Store wants a
first number of at least 1, so 0.1.0 needs --msix-version, for example 1.0.1.0.
"""
import argparse
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

from build_release import DIST, H2E, LICENSES, ROOT, STUDIO

SRC = STUDIO / "msix"
FILES = [(DIST / "GogashareStudio.exe", "GogashareStudio.exe"), (DIST / "html2exe-cli.exe", "html2exe-cli.exe"),
         (ROOT / "LICENSE", "LICENSE.txt"), (LICENSES, "THIRD-PARTY-LICENSES.txt"),
         (STUDIO / "NOTICE", "NOTICE.txt"), (H2E / "NOTICE", "NOTICE-Html2Exe.txt")]


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--version", required=True)
    ap.add_argument("--msix-version", default="")
    ap.add_argument("--sdk", required=True)
    ap.add_argument("--name", default="Gogashare.Studio.Test")
    ap.add_argument("--publisher", default="CN=Test")
    ap.add_argument("--publisher-name", default="Test")
    a = ap.parse_args()
    v = a.msix_version or a.version.removeprefix("v") + ".0"
    if not re.fullmatch(r"\d+\.\d+\.\d+\.0", v):
        sys.exit(f"the package version must look like 1.2.3.0: {v}")
    if v.startswith("0."):
        print("note: the Store does not take a version that starts with 0")
    sdk, out = Path(a.sdk).resolve(), DIST / f"GogashareStudio-{a.version.removeprefix('v')}-store-unsigned.msix"
    with tempfile.TemporaryDirectory() as td:
        td = Path(td)
        pkg = td / "pkg"
        shutil.copytree(SRC / "Assets", pkg / "Assets")
        for src, name in FILES:
            shutil.copy2(src, pkg / name)
        m = (SRC / "AppxManifest.xml").read_text(encoding="utf-8")
        for k, val in {"NAME": a.name, "PUBLISHER": a.publisher, "VERSION": v, "PUBLISHER_NAME": a.publisher_name}.items():
            m = m.replace(f"%{k}%", val.replace("&", "&amp;").replace('"', "&quot;").replace("<", "&lt;"))
        (pkg / "AppxManifest.xml").write_text(m, encoding="utf-8", newline="\n")

        def run(*cmd):
            r = subprocess.run([str(c) for c in cmd], cwd=td, capture_output=True, text=True, errors="replace")
            if r.returncode:
                sys.exit(f"{Path(cmd[0]).name} failed:\n{r.stdout}\n{r.stderr}")
        run(sdk / "makepri.exe", "createconfig", "/cf", td / "pri.xml", "/dq", "en-US", "/o")
        c = (td / "pri.xml").read_text(encoding="utf-8-sig")
        c = re.sub(r"<packaging>.*?</packaging>", "", c, flags=re.S)  # one resources.pri with every size
        (td / "pri.xml").write_text(c, encoding="utf-8")
        run(sdk / "makepri.exe", "new", "/pr", pkg, "/cf", td / "pri.xml", "/mn", pkg / "AppxManifest.xml", "/of", pkg / "resources.pri", "/o")
        run(sdk / "makeappx.exe", "pack", "/o", "/h", "SHA256", "/d", pkg, "/p", out)
    print(out, out.stat().st_size)


if __name__ == "__main__":
    main()
