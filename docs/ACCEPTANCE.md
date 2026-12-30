# Operator acceptance checks

The CI pipeline builds the native binary and runs the same end-to-end operator workflow on clean Linux and Windows runners using the scripts below. This validates the CLI workflow and host-specific binary execution in CI; it does not replace acceptance on the operator's own target machine or a review of that machine's access controls.

Run manually with a freshly built or downloaded SEM binary. The scripts create a unique temporary workspace and remove only their own temporary test data when finished.

## Linux

```sh
bash scripts/acceptance.sh ./sem
```

## Windows PowerShell

```powershell
.\scripts\acceptance.ps1 -SemPath .\sem.exe
```

## Checks performed

- Version output and workspace initialization.
- Case creation and evidence import/list/verify.
- Custody recording and audit event listing/chain verification.
- Read-only storage check with no corrupt or missing objects.
- Evidence export with byte-for-byte (Linux) or SHA-256 (Windows) integrity comparison.
- A second export to the same destination must fail without changing the existing file.

The workspace is isolated through `SCARYNET_HOME`. The scripts clean up their own temporary directories; they do not touch any pre-existing SEM workspace. On Windows, review the inherited ACL on the workspace parent; SEM does not rewrite Windows ACLs.
