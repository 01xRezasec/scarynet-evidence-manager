# ScaryNet Evidence Manager

**ScaryNet | Think. Build. Secure.**

ScaryNet Evidence Manager (SEM) is a local-first command-line tool for managing digital evidence during authorized security assessments, Red Team operations, incident response, and digital forensics.

> Development status: active development. Not yet declared production-ready.

## Current capabilities

- Initialize a local workspace with SQLite metadata and private directories.
- Create and list cases.
- Import regular files into SHA-256 content-addressed storage.
- Refuse symlink sources and avoid overwriting existing evidence objects.
- List evidence in a case, verify stored content against its recorded digest, and export a verified copy without overwriting an existing destination.
- Record case, evidence-import, and chain-of-custody actions in a hash-linked audit log; inspect recorded events with `sem audit list`; SQLite triggers reject ordinary updates and deletes to audit rows.
- Verify the audit event chain.
- Run a read-only storage reconciliation to identify orphaned, corrupt, missing, and staging objects. A corrupt object that still exists at its expected path is reported as corrupt, not missing.

## Requirements

- Go 1.26 or newer to build from source.
- Windows amd64, Linux amd64, and Linux arm64 are the initial prebuilt targets.

## Build and test from source

```sh
git clone https://github.com/01xRezasec/scarynet-evidence-manager.git
cd scarynet-evidence-manager
go mod tidy
go test ./...
go build -trimpath -o sem .
```

On Windows, the resulting executable is `sem.exe`.

## Prebuilt binaries

Tagged source revisions matching `v*` trigger the packaging workflow. It builds:

- Windows amd64: `sem_<version>_windows_amd64.zip`
- Linux amd64: `sem_<version>_linux_amd64.tar.gz`
- Linux arm64: `sem_<version>_linux_arm64.tar.gz`

The workflow also produces `SHA256SUMS` for the archives. These are build artifacts attached to the GitHub Actions run; the workflow does not publish a GitHub Release or create a tag. See [Release packaging](docs/RELEASING.md) for verification and installation notes.

After extracting the archive, run `sem version` to inspect the embedded version, commit, and build date.

## Usage

```sh
sem init
sem case create --title "Engagement Alpha" --notes "Authorized assessment"
sem case list
sem evidence add --case CASE_ID ./path/to/evidence.bin
sem evidence list --case CASE_ID
sem evidence verify EVIDENCE_ID
sem evidence export EVIDENCE_ID ./exported-evidence.bin
sem audit list
sem custody record --evidence EVIDENCE_ID --action transferred --note "Handed to analyst"
sem audit
sem storage check
sem version
```

The workspace defaults to the operating system user configuration directory. Set `SCARYNET_HOME` to use a specific location. Run `sem init` after installing SEM and again after upgrading when a schema migration is required; commands refuse uninitialized, outdated, or newer-than-supported workspaces.

## Operator acceptance

Follow [Operator acceptance checks](docs/ACCEPTANCE.md) on each supported operating system before treating a build as accepted for operational use. The checks use an isolated temporary workspace and exercise the complete case, import, verification, custody, audit, storage, and export workflow.

## Storage layout

- `sem.db`: case and evidence metadata plus audit events.
- `evidence/sha256/`: immutable-by-convention content-addressed evidence objects.
- `staging/`: temporary files used during import.

## Security model and limitations

SEM is not tamper-proof. SHA-256 detects content changes only when compared with a trusted recorded digest. A local administrator or attacker controlling the host can alter the database, files, and local audit history. Preserve independent backups and exported checkpoints for stronger assurance.

Imports are staged and synced before a no-overwrite hard-link operation places the object in content-addressed storage. If a metadata transaction fails after an object has been placed, the object may remain unreferenced. This intentionally favors evidence preservation over eager cleanup; `sem storage check` performs read-only reconciliation and reports orphaned objects, corrupt objects, missing references, and staging files. It does not delete or repair anything. Crash recovery and external audit checkpoints remain planned work.

See [Changelog](CHANGELOG.md), [Architecture](docs/ARCHITECTURE.md), [Threat Model](docs/THREAT_MODEL.md), [Security Policy](docs/SECURITY.md), and [Release packaging](docs/RELEASING.md).

## License

MIT. See LICENSE.
