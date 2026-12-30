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

SEM-managed workspace, evidence, object-store, and staging directories are created with owner-only permissions (0700). On POSIX systems, existing managed directories with group/other access are rejected rather than silently chmod'ed; symlinks and non-directory paths are rejected. This avoids unexpectedly changing permissions on a user-supplied workspace. The database file is created with owner read/write permissions (0600) and existing POSIX database files are restricted to 0600 during initialization/open. On Windows, Go's portable file mode API does not provide secure ACL management; database access is governed by the parent directory's inherited Windows ACL. Users must keep the workspace under a user-private location and verify its ACL when using a custom path. Existing workspace directory ACLs/permissions are not silently rewritten.

## Integrity model

Evidence is stored by content digest. Import copies into a private staging file while calculating SHA-256, syncs and closes that file, then uses a no-overwrite hard-link operation to place the content-addressed object before committing metadata. Evidence verification validates the recorded digest and requires the database path to match the digest-derived canonical object path before opening the object. Evidence export verifies the source object first, creates a new destination exclusively (never overwriting an existing file), hashes the copied bytes, syncs the output, and records an export event in the audit log. It rejects symlinks and special files and checks that the opened file is the same regular file inspected without following links. Existing objects are verified and never overwritten. This relies on staging and object storage residing on the same filesystem; unsupported hard-link filesystems fail closed.

Audit events are designed as an append-only, hash-linked sequence. Verification checks contiguous sequence numbers, previous-hash links, and each event hash. Hash chaining can expose modification when a trusted checkpoint exists; it cannot protect against an attacker who controls the host, database, and all checkpoints.

## Schema evolution

Every schema change is versioned in schema_migrations and applied in a transaction. The current schema is version 4:

1. **Version 1 — baseline:** cases, evidence (with unique stored paths), audit events, and lookup indexes.
2. **Version 2 — audit payload:** adds the non-null payload column with an empty default, preserving existing audit rows.
3. **Version 3 — append-only audit:** installs SQLite triggers that reject ordinary UPDATE and DELETE operations on audit events.
4. **Version 4 — shared evidence objects:** rebuilds the evidence table without the stored_path uniqueness constraint, copies every existing row, and recreates its lookup indexes. This allows separate evidence records to reference one content-addressed object.

Initialization pins SQLite to one connection because foreign-key enforcement is connection-local, enables and verifies foreign keys before migration work, rejects database symlinks and special files, applies restrictive POSIX database-file permissions, rejects databases from a newer schema version, and checks referential integrity after migration. Windows ACLs are inherited from the workspace parent and are not rewritten by SEM. The baseline and each migration are transactional. A failed migration must leave the previous schema and its rows intact. Existing case, evidence, and audit data must not be silently discarded.

The migration tests construct the original version-1 schema, preserve representative legacy rows through all migrations, verify indexes and audit triggers, confirm foreign-key enforcement, check idempotent initialization, reject future schema versions, and exercise rollback when legacy data violates a foreign key.
