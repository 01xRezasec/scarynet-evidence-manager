# Changelog

All notable changes to ScaryNet Evidence Manager (SEM) are documented here.

This project follows a release-oriented versioning approach. Changes are grouped by published version.

## [1.0.0] - 2026-12-30

### Added
- Local-first CLI workspace initialized with `sem init`, using SQLite metadata and private evidence directories.
- Case creation and listing for organizing authorized security assessments and investigations.
- SHA-256 content-addressed evidence import with staging, no-overwrite object placement, and recorded size and digest.
- Evidence listing and integrity verification against the recorded digest and canonical object path.
- Verified evidence export that refuses to overwrite an existing destination.
- Chain-of-custody event recording for evidence handling and transfer.
- Hash-linked audit history with sequence and chain verification; SQLite triggers reject ordinary audit-row updates and deletes.
- Read-only storage reconciliation for orphaned, corrupt, missing, and staging objects.
- Version command reporting the embedded version, source commit, and UTC build timestamp.
- CI validation and operator acceptance on Windows and Linux, plus release cross-compilation for Windows amd64, Linux amd64, and Linux arm64.
- Release packaging workflow that creates platform archives and SHA-256 checksums for tagged source revisions.

### Security and operational limitations
- SEM preserves and verifies evidence supplied by the operator; it does not discover vulnerabilities, collect evidence from remote systems, or perform malware analysis automatically.
- A matching SHA-256 digest demonstrates content consistency with the recorded digest; it does not independently prove source authenticity, collection time, or legal admissibility.
- A local administrator or attacker controlling the host, database, and files can alter local evidence and audit history. Independent backups and externally preserved signed checkpoints are required for stronger assurance.
- Windows workspace access depends on inherited filesystem ACLs, which operators must review.
- Storage reconciliation is read-only and reports problems; it does not automatically repair or delete evidence.
