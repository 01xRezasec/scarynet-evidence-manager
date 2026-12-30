# ScaryNet Evidence Manager (SEM)

**ScaryNet | Think. Build. Secure.**

[![Release](https://img.shields.io/github/v/release/01xRezasec/scarynet-evidence-manager?display_name=tag)](https://github.com/01xRezasec/scarynet-evidence-manager/releases/latest)
[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20Linux-lightgrey)](#supported-platforms)

ScaryNet Evidence Manager (SEM) is a **local-first command-line tool** for organizing digital evidence and maintaining verifiable records of evidence handling during authorized security assessments, Red Team engagements, incident response, and digital forensics.

SEM helps an operator preserve imported files, check their integrity, organize them into cases, record custody events, and inspect an append-only, hash-linked audit history. It runs locally and does not require a hosted service.

> **Release status:** v1.0.0 is published. SEM is an early-stage forensic support utility; evaluate it in your own environment and follow the documented acceptance checks before operational use.

## Contents

- [Why SEM](#why-sem)
- [Capabilities](#capabilities)
- [How it works](#how-it-works)
- [Supported platforms](#supported-platforms)
- [Download and install](#download-and-install)
- [Complete operator documentation](#complete-operator-documentation)
- [Build from source](#build-from-source)
- [Quick start](#quick-start)
- [Command reference](#command-reference)
- [Workspace and storage layout](#workspace-and-storage-layout)
- [Integrity, audit, and chain of custody](#integrity-audit-and-chain-of-custody)
- [Security model and limitations](#security-model-and-limitations)
- [Operator acceptance tests](#operator-acceptance-tests)
- [Development](#development)
- [Reporting security issues](#reporting-security-issues)
- [Roadmap](#roadmap)
- [License](#license)

## Why SEM

Digital evidence can lose value when files are overwritten, modified, poorly organized, or transferred without a reliable record. SEM provides a small local workflow to help operators:

- organize work by investigation or engagement;
- import evidence into content-addressed storage;
- record a SHA-256 digest and byte size;
- verify stored evidence against its recorded digest;
- export a verified copy without overwriting an existing destination;
- record custody actions and inspect the audit history.

SEM is designed to support an evidence-handling workflow. It does **not** replace a forensic acquisition suite, a case-management platform, an evidence policy, or legal review.

## Capabilities

| Area | Capability |
| --- | --- |
| Workspace | Initialize a local workspace with SQLite metadata and private directories |
| Cases | Create and list investigation or engagement cases |
| Evidence intake | Import regular files into SHA-256 content-addressed storage |
| Safe handling | Reject symlink sources and avoid overwriting existing evidence objects |
| Integrity | Verify evidence content against its recorded SHA-256 digest and canonical storage path |
| Export | Export a verified copy without overwriting an existing destination |
| Chain of custody | Record evidence handling and transfer events |
| Audit | List audit events and verify the hash-linked event chain |
| Storage health | Read-only reconciliation for orphaned, corrupt, missing, and staging objects |
| Versioning | Display embedded version, source commit, and build timestamp |

## How it works

1. **Initialize** a workspace. SEM creates its SQLite database and managed storage directories.
2. **Create a case** to group evidence for an engagement or investigation.
3. **Import evidence.** SEM reads a regular file, calculates SHA-256 while staging it, syncs the staged content, and places it in content-addressed storage without replacing an existing object.
4. **Verify evidence.** SEM checks the stored content against its recorded digest and validates the expected digest-derived storage path.
5. **Record custody events** when evidence is handled or transferred.
6. **Audit the history** by listing events and verifying sequence continuity and hash links.
7. **Check storage** to identify inconsistencies without automatically deleting or repairing data.
8. **Export** a verified copy to a destination that must not already exist.

## Supported platforms

Prebuilt v1.0.0 archives are provided for:

| Operating system | Architecture | Release asset |
| --- | --- | --- |
| Windows | x86-64 (amd64) | `sem_v1.0.0_windows_amd64.zip` |
| Linux | x86-64 (amd64) | `sem_v1.0.0_linux_amd64.tar.gz` |
| Linux | ARM64 | `sem_v1.0.0_linux_arm64.tar.gz` |

Other operating systems and architectures are not official v1.0.0 prebuilt targets. Building from source may be possible on additional Go-supported platforms, but those targets are not covered by the published operator-acceptance matrix.

## Download and install

1. Open the [v1.0.0 GitHub Release](https://github.com/01xRezasec/scarynet-evidence-manager/releases/tag/v1.0.0).
2. Download the archive matching your operating system and CPU architecture.
3. Verify the archive checksum using the accompanying `SHA256SUMS` file and a trusted copy of that checksum file.
4. Extract the archive.
5. Run the version command to inspect the build metadata.

### Linux

Download the matching Linux archive from the release page, then:

```sh
tar -xzf sem_v1.0.0_linux_amd64.tar.gz
chmod +x sem
./sem version
```

For ARM64, substitute `sem_v1.0.0_linux_arm64.tar.gz` in the extraction command.

Verify an archive against the downloaded checksum manifest from the directory containing both files:

```sh
sha256sum -c SHA256SUMS
```

### Windows PowerShell

Extract `sem_v1.0.0_windows_amd64.zip` using File Explorer or:

```powershell
Expand-Archive .\sem_v1.0.0_windows_amd64.zip -DestinationPath .\sem
.\sem\sem.exe version
```

To calculate the archive digest:

```powershell
Get-FileHash .\sem_v1.0.0_windows_amd64.zip -Algorithm SHA256
```

Compare the displayed digest with the corresponding entry in `SHA256SUMS`. A checksum downloaded from the same untrusted source as the archive is not an independent authenticity guarantee.

## Complete operator documentation

The README is the project overview. The detailed operator documentation is maintained separately:

| Guide | What it covers |
| --- | --- |
| [Installation](docs/INSTALLATION.md) | Supported binaries, checksum verification, Windows/Linux installation, and troubleshooting |
| [User Guide](docs/USER_GUIDE.md) | Complete workflow from workspace initialization through evidence export |
| [Command Reference](docs/COMMAND_REFERENCE.md) | Commands, arguments, flags, outputs, and v1.0.0 scope |
| [Evidence Workflow](docs/EVIDENCE_WORKFLOW.md) | Intake, independent hash comparison, custody, verification, and export practices |
| [Operations and Backup](docs/OPERATIONS.md) | Workspace layout, access control, backups, restore testing, and recovery |
| [Architecture](docs/ARCHITECTURE.md) | Components, data layout, integrity design, and schema migrations |
| [Threat Model](docs/THREAT_MODEL.md) | Assets, trust boundaries, mitigations, and out-of-scope threats |
| [Security Policy](docs/SECURITY.md) | Responsible vulnerability reporting and security expectations |
| [Operator Acceptance](docs/ACCEPTANCE.md) | Local acceptance checks and CI coverage |
| [Release Process](docs/RELEASING.md) | Tagged build and release procedure |
| [Changelog](CHANGELOG.md) | Published version history |

## Build from source

Requirements:

- Go 1.26 or newer;
- Git.

```sh
git clone https://github.com/01xRezasec/scarynet-evidence-manager.git
cd scarynet-evidence-manager
go mod tidy
go test ./...
go build -trimpath -o sem .
```

On Windows, build with:

```powershell
go build -trimpath -o sem.exe .
.\sem.exe version
```

Run the test suite before using a locally built binary. See [Architecture](docs/ARCHITECTURE.md) and [Operator acceptance](docs/ACCEPTANCE.md) for additional technical details.

## Quick start

The following example uses placeholder IDs. Replace `CASE_ID` and `EVIDENCE_ID` with the identifiers printed by SEM.

```sh
# 1. Initialize the local workspace
sem init

# 2. Create a case
sem case create --title "Engagement Alpha" --notes "Authorized assessment"

# 3. List cases and copy the case ID
sem case list

# 4. Import a file (replace CASE_ID and the file path)
sem evidence add --case CASE_ID ./path/to/evidence.bin

# 5. List evidence in the case and copy the evidence ID
sem evidence list --case CASE_ID

# 6. Verify the stored evidence
sem evidence verify EVIDENCE_ID

# 7. Record a custody transfer
sem custody record --evidence EVIDENCE_ID --action transferred --note "Handed to analyst"

# 8. Review events and verify the audit chain
sem audit list
sem audit

# 9. Check storage consistency (read-only)
sem storage check

# 10. Export a verified copy to a new destination
sem evidence export EVIDENCE_ID ./exported-evidence.bin

# 11. Inspect build metadata
sem version
```

The workspace defaults to the operating system's user configuration directory under `scarynet/evidence-manager`. Set `SCARYNET_HOME` to select a custom workspace location. Use a private directory that is not shared with untrusted users.

Run `sem init` after installing SEM. Run it again after upgrading when a schema migration is required. SEM refuses uninitialized, outdated, or newer-than-supported workspaces rather than silently proceeding with an unsupported schema.

## Command reference

| Command | Purpose |
| --- | --- |
| `sem init` | Initialize the workspace and database |
| `sem case create --title "..." --notes "..."` | Create a case |
| `sem case list` | List cases |
| `sem evidence add --case CASE_ID PATH` | Import a file into a case |
| `sem evidence list --case CASE_ID` | List evidence associated with a case |
| `sem evidence verify EVIDENCE_ID` | Verify stored evidence integrity |
| `sem evidence export EVIDENCE_ID DESTINATION` | Export a verified copy without overwriting |
| `sem custody record --evidence ID --action ACTION --note "..."` | Record a custody event |
| `sem audit list` | List recorded audit and custody events |
| `sem audit` | Verify the audit event chain |
| `sem storage check` | Read-only storage reconciliation |
| `sem version` | Display build version metadata |

For exact flags and command-specific help, use:

```sh
sem --help
sem case --help
sem evidence --help
sem custody --help
sem audit --help
sem storage --help
```

## Workspace and storage layout

The workspace contains:

- `sem.db` — case metadata, evidence metadata, schema version, and audit events;
- `evidence/sha256/` — content-addressed evidence objects;
- `staging/` — temporary files used during evidence imports.

On POSIX systems, SEM-managed directories are created with owner-only permissions and the database file is restricted to owner read/write access. Existing managed directories with unsafe group/other access are rejected rather than silently changed. On Windows, access is controlled by inherited filesystem ACLs; operators must review ACLs on the workspace parent, especially when using a custom path.

Do not manually edit the database or object store. Do not place the workspace inside a synchronized or shared folder unless its access controls and synchronization behavior have been assessed.

## Integrity, audit, and chain of custody

### Evidence integrity

SEM calculates SHA-256 during import and stores the object under a digest-derived path. Verification checks the file content against the recorded digest and validates that the metadata points to the expected canonical object path.

A successful verification means the current content matches the digest recorded in the SEM workspace. It does **not** independently prove who collected the file, when it was collected, where it originated, or that the original acquisition was sound.

### Chain of custody and audit history

Custody records and other audit events are stored in a sequence with hash links. Audit verification checks event sequence continuity, previous-hash links, and event hashes. SQLite triggers reject ordinary updates and deletes to audit rows.

These controls help detect certain accidental or unauthorized changes. They are not a cryptographic signature, trusted timestamp, or protection against an attacker who controls the host and database.

### Storage check

`sem storage check` is read-only. It reports storage inconsistencies such as orphaned objects, corrupt objects, missing references, and staging files. It does not delete files, repair the database, or automatically restore evidence. Investigate findings and preserve a separate copy before attempting manual recovery.

## Security model and limitations

SEM is intended to assist authorized evidence handling. Important limitations:

- SEM is **not tamper-proof**.
- A local administrator/root user or an attacker controlling the host, process, database, or filesystem may alter local evidence and audit history.
- SHA-256 proves content consistency only relative to a trusted recorded digest; it does not establish source authenticity or legal admissibility.
- A hash chain is not a digital signature and does not provide non-repudiation.
- Windows workspace protection depends on inherited filesystem ACLs, which the operator must review.
- SEM does not acquire evidence from remote systems, discover vulnerabilities, perform malware analysis, or automatically collect logs.
- Storage reconciliation reports problems but does not automatically repair or delete anything.
- Crash recovery and external audit checkpoints are not provided as a complete external trust mechanism in v1.0.0.

For stronger assurance, preserve independent backups and signed or otherwise trusted audit checkpoints outside the evidence host. Follow your organization's evidence-handling, privacy, retention, and legal requirements.

Read the full [Threat Model](docs/THREAT_MODEL.md) and [Security Policy](docs/SECURITY.md) before operational deployment.

## Operator acceptance tests

CI runs unit/integration tests and native operator-acceptance workflows on Windows and Linux. You can also run the acceptance scripts locally.

Linux:

```sh
bash scripts/acceptance.sh ./sem
```

Windows PowerShell:

```powershell
.\scripts\acceptance.ps1 -SemPath .\sem.exe
```

The scripts use an isolated temporary workspace and test initialization, case creation, evidence import/list/verification, custody recording, audit verification, read-only storage check, export integrity, and refusal to overwrite an existing export destination. They clean up only their own temporary test data.

These checks do not replace testing on the actual target host or reviewing its access controls. See [docs/ACCEPTANCE.md](docs/ACCEPTANCE.md).

## Development

The project uses Go, Cobra, SQLite, SHA-256 from the Go standard library, and Go's testing framework.

Useful commands:

```sh
gofmt -w .
go mod tidy
go vet ./...
go test ./...
go test -race ./...
```

Before proposing a change:

1. Open an issue describing the problem or proposed improvement.
2. Keep changes focused and include tests for behavior changes.
3. Update documentation when commands, security behavior, or limitations change.
4. Run formatting, tests, and relevant operator-acceptance checks.
5. Never include real evidence, client data, credentials, or secrets in commits or test fixtures.

See the [Architecture](docs/ARCHITECTURE.md), [User Guide](docs/USER_GUIDE.md), [Command Reference](docs/COMMAND_REFERENCE.md), [Release packaging](docs/RELEASING.md), and [Changelog](CHANGELOG.md).

## Reporting security issues

Do not publish sensitive vulnerability details in a public issue. Follow [SECURITY.md](docs/SECURITY.md) and use the private reporting route listed in the repository's GitHub security contact settings. Include the affected version, operating system, reproduction steps, and potential impact. Never include real client evidence or personal data.

## Roadmap

The following are areas for future evaluation, not promises of delivery:

- stronger crash-recovery workflows for interrupted imports;
- externally preserved and verifiable audit checkpoints;
- expanded operator documentation and recovery guidance;
- additional platform testing and packaging;
- richer investigation reports and evidence metadata.

Feature proposals and focused bug reports are welcome through GitHub Issues.

## Project links

- [Source code](https://github.com/01xRezasec/scarynet-evidence-manager)
- [Latest release](https://github.com/01xRezasec/scarynet-evidence-manager/releases/latest)
- [v1.0.0 release assets](https://github.com/01xRezasec/scarynet-evidence-manager/releases/tag/v1.0.0)
- [ScaryNet](https://01xrezasec.github.io/)

## License

SEM is released under the [MIT License](LICENSE).

## Contributing and community

- [Contribution guidelines](CONTRIBUTING.md)
- [Code of Conduct](CODE_OF_CONDUCT.md)
- [Bug report template](.github/ISSUE_TEMPLATE/bug_report.yml)
- [Feature request template](.github/ISSUE_TEMPLATE/feature_request.yml)
- [Pull request template](.github/PULL_REQUEST_TEMPLATE.md)

Please use synthetic or non-sensitive data in public issues and pull requests. Never upload real evidence, customer information, credentials, or investigation artifacts.
