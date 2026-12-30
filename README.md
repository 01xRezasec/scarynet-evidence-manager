# ScaryNet Evidence Manager

**ScaryNet | Think. Build. Secure.**

ScaryNet Evidence Manager (SEM) is a local-first command-line tool for managing digital evidence during authorized security assessments, Red Team operations, incident response, and digital forensics.

> Development status: active development. Not yet declared production-ready.

## Current capabilities

- Initialize a local workspace with SQLite metadata and private directories.
- Create and list cases.
- Import regular files into SHA-256 content-addressed storage.
- Refuse symlink sources and avoid overwriting existing evidence objects.
- List evidence in a case and verify stored content against its recorded digest.
- Record case, evidence-import, and chain-of-custody actions in a hash-linked audit log; SQLite triggers reject ordinary updates and deletes to audit rows.
- Verify the audit event chain.
- Run a read-only storage reconciliation to identify orphaned, corrupt, missing, and staging objects.

## Requirements

Go 1.26 or newer to build from source.

## Build and test

    git clone https://github.com/01xRezasec/scarynet-evidence-manager.git
    cd scarynet-evidence-manager
    go mod tidy
    go test ./...
    go build -o sem .

## Usage

    sem init
    sem case create --title "Engagement Alpha" --notes "Authorized assessment"
    sem case list
    sem evidence add --case CASE_ID ./path/to/evidence.bin
    sem evidence list --case CASE_ID
    sem evidence verify EVIDENCE_ID
    sem custody record --evidence EVIDENCE_ID --action transferred --note "Handed to analyst"
    sem audit
    sem storage check

On Windows, run sem.exe. Use `sem version` to inspect the embedded version, commit, and build date. Release builds inject these values through Go linker flags; local builds report `dev` and `unknown` metadata. The workspace defaults to the operating system user configuration directory. Set SCARYNET_HOME to use a specific location.

## Storage layout

- sem.db: case and evidence metadata plus audit events.
- evidence/sha256/: immutable-by-convention content-addressed evidence objects.
- staging/: temporary files used during import.

## Security model and limitations

SEM is not tamper-proof. SHA-256 detects content changes only when compared with a trusted recorded digest. A local administrator or attacker controlling the host can alter the database, files, and local audit history. Preserve independent backups and exported checkpoints for stronger assurance.

Imports are staged and synced before a no-overwrite hard-link operation places the object in content-addressed storage. If a metadata transaction fails after an object has been placed, the object may remain unreferenced. This intentionally favors evidence preservation over eager cleanup; `sem storage check` performs read-only reconciliation and reports orphaned objects, corrupt objects, missing references, and staging files. It does not delete or repair anything. Crash recovery and external audit checkpoints remain planned work.

See [Architecture](docs/ARCHITECTURE.md), [Threat Model](docs/THREAT_MODEL.md), and [Security Policy](docs/SECURITY.md).

## License

MIT. See LICENSE.
