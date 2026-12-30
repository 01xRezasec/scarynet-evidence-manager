# Architecture

## Goals

ScaryNet Evidence Manager (SEM) is a local-first CLI for organizing evidence collected during authorized security assessments, Red Team engagements, incident response, and digital forensics. The first release is CLI-first and requires no hosted service.

## Technology decisions

- Go 1.26: compiled cross-platform application and a single maintainable codebase.
- Cobra: structured CLI commands and generated help.
- SQLite: transactional metadata without a database server.
- modernc.org/sqlite: pure-Go SQLite driver; avoids a CGO toolchain requirement.
- SHA-256: standard-library content digest.
- Go testing: unit and integration test framework.

## Data layout

The workspace is selected by SCARYNET_HOME, or defaults to the operating system user configuration directory under scarynet/evidence-manager.

- sem.db: case, evidence metadata, schema version, and audit events.
- evidence/sha256/: content-addressed evidence objects.
- staging/: temporary files used during safe imports.

Workspace directories are created with owner-only permissions where supported.

## Integrity model

Evidence is stored by content digest. Import copies into a private staging file while calculating SHA-256, syncs and closes that file, then uses a no-overwrite hard-link operation to place the content-addressed object before committing metadata. Existing objects are verified and never overwritten. This relies on staging and object storage residing on the same filesystem; unsupported hard-link filesystems fail closed.

Audit events are designed as an append-only, hash-linked sequence. Hash chaining can expose modification when a trusted checkpoint exists; it cannot protect against an attacker who controls the host, database, and all checkpoints.

## Schema evolution

Every schema change must be versioned in schema_migrations. Migrations must be forward-only and covered by tests. Never silently discard evidence or case metadata during upgrades.
