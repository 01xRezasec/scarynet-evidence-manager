# Release packaging

## Scope

This workflow builds and packages SEM binaries for a tagged source revision. It does **not** create a Git tag, publish a GitHub Release, or modify the `main` branch.

## Supported initial targets

| Target | Archive |
| --- | --- |
| Windows amd64 | `sem_<version>_windows_amd64.zip` |
| Linux amd64 | `sem_<version>_linux_amd64.tar.gz` |
| Linux arm64 | `sem_<version>_linux_arm64.tar.gz` |

Each archive contains the `sem` executable (or `sem.exe` on Windows). The workflow creates a `SHA256SUMS` file containing the SHA-256 digest of each archive.

## Workflow behavior

A pushed tag matching `v*` starts `.github/workflows/release-build.yml`. Before packaging, the workflow:

1. Checks Go formatting without modifying source files.
2. Verifies module metadata with `go mod tidy -diff`.
3. Runs the full test suite and the race detector.
4. Cross-compiles all three targets with CGO disabled.
5. Injects the tag, source commit, and UTC build timestamp into `sem version`.
6. Archives the binaries, calculates SHA-256 checksums, and uploads one Actions artifact.

Artifacts are retained by GitHub Actions for 30 days. They are not permanent release assets.

## Operator verification

Download the artifact from the successful workflow run. On Linux, verify the archive before extraction:

```sh
sha256sum -c SHA256SUMS
tar -xzf sem_<version>_linux_amd64.tar.gz
./sem version
```

For Windows, verify the ZIP's listed SHA-256 using a trusted local tool, then extract `sem.exe` and run:

```powershell
Get-FileHash .\sem_<version>_windows_amd64.zip -Algorithm SHA256
.\sem.exe version
```

Compare the displayed digest with the corresponding line in `SHA256SUMS`. Do not treat a checksum downloaded from the same untrusted location as an independent authenticity guarantee.

## Release gate

Creating a tag and publishing a public GitHub Release are separate maintainer decisions. Do not create a version tag until the release review, supported-platform tests, documentation, and operator acceptance checks are complete. Publishing a GitHub Release requires an explicit approval beyond adding this packaging workflow.
