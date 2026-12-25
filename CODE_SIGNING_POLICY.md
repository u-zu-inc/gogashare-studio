# Code signing policy

**The files have no Windows signature.** Windows may warn at the first start
after a download. [Why, and what to do](README.md#the-windows-warning).

We applied to SignPath Foundation, which signs open source projects free of
charge, on 2026-12-25. The application was not accepted: the project is new, and
there is not yet enough public evidence that it is known and used. We plan to
apply again when there is. Until then no release is signed.

What we want to have signed, all built from this repository by GitHub Actions:
`GogashareStudio.exe`, `gogashare-studio-cli.exe`, `Html2Exe.exe`,
`html2exe-cli.exe`, `uninstall.exe` and the installer `GogashareStudio-<version>-Setup.exe`. Games made by users are never signed by this project.

Team roles:

- Authors and reviewers: [members of the u-zu-inc organization](https://github.com/orgs/u-zu-inc/people).
  Each change proposed by a non-committer is reviewed by a team member.
- Approvers: the organization owners. Each signing request would be approved
  by hand before a release is signed.

Everyone with access uses multi-factor authentication.

Until then, compare a download with `SHA256SUMS.txt` on the release page.

## Proof of where a file was built

Releases after 0.1.0 come with a build attestation from GitHub: a signed public
record that a file was built by GitHub Actions from this repository, and from
which commit. It covers the installer, the zips and the exes in them. It does not change the
Windows warning, and it does not say that a file is free of bugs.

The records are on the
[attestations page](https://github.com/u-zu-inc/gogashare-studio/attestations).
To check a file, use the [GitHub CLI](https://cli.github.com/):

```
gh attestation verify Html2Exe-<version>-windows-amd64.zip --repo u-zu-inc/gogashare-studio
```

Privacy: [Studio](studio/PRIVACY.md), [Html2Exe](html2exe/PRIVACY.md).
