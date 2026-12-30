# ScaryNet Evidence Manager

**ScaryNet | Think. Build. Secure.**

ScaryNet Evidence Manager (SEM) is a local-first command-line tool for managing digital evidence during authorized security assessments, Red Team operations, incident response, and digital forensics.

> Development status: foundation in progress. This repository is not yet a production-ready evidence-handling system.

## Design principles

- Local-first; no cloud account or hosted service required.
- Preserve evidence as imported; never silently overwrite an existing object.
- Content-addressed storage using SHA-256.
- Transactional metadata with SQLite.
- Auditable case and custody operations.
- Explicit verification and honest security boundaries.
- Cross-platform distribution where practical.

## Planned v1 capabilities

- Initialize a secure local workspace.
- Create and manage cases.
- Import evidence into content-addressed storage.
- Verify evidence integrity against recorded SHA-256 digests.
- Record chain-of-custody events in a hash-linked audit log.
- Export evidence manifests and case reports.
- Backup and restore workspace data.

## Requirements

Go 1.24 or newer to build from source.

## Build

    git clone https://github.com/01xRezasec/scarynet-evidence-manager.git
    cd scarynet-evidence-manager
    go mod tidy
    go test ./...
    go build -o sem .

## Initial commands

    ./sem init
    ./sem version

On Windows, run sem.exe instead. The workspace defaults to the operating system user configuration directory. Set SCARYNET_HOME to use a specific location.

## Documentation

- [Architecture](docs/ARCHITECTURE.md)
- [Threat model](docs/THREAT_MODEL.md)
- [Security policy](docs/SECURITY.md)

## Security limitations

SEM is not tamper-proof. SHA-256 detects content changes only when compared with a trusted digest. A local administrator or attacker controlling the host can alter the database, files, and local audit history. Preserve independent backups and exported checkpoints for stronger assurance.

## License

MIT. See LICENSE.
