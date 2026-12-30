# Threat Model

## Assets

- Original evidence content and its SHA-256 digest.
- Case metadata and timestamps.
- Chain-of-custody and audit history.
- Workspace configuration and backups.

## Trust boundaries

SEM runs under the current operating-system account. The local filesystem, OS account, administrator/root, and machine are outside the application's ability to fully secure.

## Threats considered

- Accidental evidence modification after import.
- Accidental overwrite or duplicate import.
- Invalid case references and malformed input.
- Path traversal through user-controlled names.
- Interrupted writes and partial imports.
- Unnoticed changes to stored evidence.
- Unsafe export destinations or exporting corrupted evidence.
- Symlink substitution of a stored evidence object.
- Database path substitution intended to make verification inspect files outside the content-addressed object store.
- Audit sequence alteration or gaps.
- Accidental database corruption.
- Partial or interrupted schema upgrades.
- Migration of legacy databases containing invalid foreign-key references.
- Opening a workspace created by a newer, unsupported SEM version.

## Implemented mitigations

- Content-addressed storage and SHA-256 verification; export revalidates the object and copied bytes, refuses destination overwrite, and appends an audit event.
- Private POSIX workspace, evidence, object-store, and staging directories; reject symlink/non-directory workspace paths and unsafe existing directory permissions.
- Database file mode 0600 on POSIX; Windows access remains dependent on inherited ACLs and must be reviewed by the operator.
- No-overwrite file creation and restrictive workspace permissions.
- SQLite transactions and versioned schema migrations (currently versions 1–4).
- Connection-local SQLite foreign-key enforcement enabled and verified on a pinned connection.
- Migration rollback on failure, post-migration foreign-key checks, and refusal to downgrade a database with a newer schema version.
- Staging, file sync, and no-overwrite object placement for evidence imports.
- SQLite triggers that reject ordinary UPDATE and DELETE operations against audit events; these are defense-in-depth and can be bypassed by an attacker who controls the database file or schema.
- Append-only, hash-linked audit events.
- Explicit verification commands and backup/restore documentation.
- Stored-object verification validates SHA-256 identifiers and enforces the canonical digest-derived object path before opening files; it rejects symlinks and special files. Storage reconciliation retains path-mismatched database records as references to avoid misleading orphan/missing classifications.
- Audit verification checks contiguous sequence numbers as well as hash links.

## Out of scope

- Protection from a malicious local administrator or root user.
- Protection when an attacker controls the running process or host.
- Hardware-backed key custody.
- Remote evidence synchronization and multi-user collaboration.

## Security claims

SEM must not be described as tamper-proof. A hash chain is not a digital signature and does not provide non-repudiation. For stronger assurance, preserve signed manifests or audit checkpoints outside the evidence host.
