#!/usr/bin/env python3
"""Make the Microsoft Store package (MSIX) from the exes in dist/.

    python tools/build_release.py --version 1.2.3
    python tools/build_msix.py --version 1.2.3 --sdk DIR

DIR holds makeappx.exe and makepri.exe (Windows SDK, or bin/<version>/x64 of
the NuGet package Microsoft.Windows.SDK.BuildTools). Windows only.

The identity comes from studio/msix/identity.json. The package is not signed:
the Store signs it after its review. --sign THUMBPRINT signs a copy for tests
with a certificate of your own store (see studio/msix/README.md).

Package version: the first number plus 1, and 0 at the end, because the Store
takes no version that starts with 0 and keeps the fourth number for itself.
0.1.3 becomes 1.1.3.0, and a later 1.0.0 becomes 2.0.0.0.
"""
import argparse
import json
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

from build_release import DIST, H2E, LICENSES, ROOT, STUDIO

SRC = STUDIO / "msix"
FILES = [(DIST / "GogashareStudio.exe", "GogashareStudio.exe"), (DIST / "gogashare-studio-cli.exe", "gogashare-studio-cli.exe"),
         (DIST / "html2exe-cli.exe", "html2exe-cli.exe"),
         (ROOT / "LICENSE", "LICENSE.txt"), (LICENSES, "THIRD-PARTY-LICENSES.txt"),
         (STUDIO / "NOTICE", "NOTICE.txt"), (H2E / "NOTICE", "NOTICE-Html2Exe.txt")]


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--version", required=True)
    ap.add_argument("--sdk", required=True)
    ap.add_argument("--sign", default="", help="thumbprint of a test certificate; needs signtool.exe in DIR")
    a = ap.parse_args()
    m = re.fullmatch(r"v?(\d+)\.(\d+)\.(\d+)", a.version)
    if not m:
        sys.exit(f"version must look like 1.2.3: {a.version}")
    v = f"{int(m[1]) + 1}.{m[2]}.{m[3]}.0"
    who = json.loads((SRC / "identity.json").read_text(encoding="utf-8"))
    sdk, out = Path(a.sdk).resolve(), DIST / f"GogashareStudio-{a.version.removeprefix('v')}-store-unsigned.msix"
    with tempfile.TemporaryDirectory() as td:
        td = Path(td)
        pkg = td / "pkg"
        shutil.copytree(SRC / "Assets", pkg / "Assets")
        for src, name in FILES:
            shutil.copy2(src, pkg / name)
        m = (SRC / "AppxManifest.xml").read_text(encoding="utf-8")
        for k, val in {"NAME": who["Name"], "PUBLISHER": who["Publisher"], "VERSION": v, "PUBLISHER_NAME": who["PublisherDisplayName"]}.items():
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
        print(out, v, out.stat().st_size)
        if a.sign:
            test = out.with_name(out.name.replace("unsigned", "test-signed"))
            shutil.copy2(out, test)
            run(sdk / "signtool.exe", "sign", "/fd", "SHA256", "/sha1", a.sign, test)
            print(test)


if __name__ == "__main__":
    main()
