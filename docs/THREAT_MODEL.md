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
- Accidental database corruption.

## Planned mitigations

- Content-addressed storage and SHA-256 verification.
- No-overwrite file creation and restrictive workspace permissions.
- SQLite transactions and versioned schema migrations.
- Staging plus atomic rename for evidence imports.
- Append-only, hash-linked audit events.
- Explicit verification commands and backup/restore documentation.

## Out of scope

- Protection from a malicious local administrator or root user.
- Protection when an attacker controls the running process or host.
- Hardware-backed key custody.
- Remote evidence synchronization and multi-user collaboration.

## Security claims

SEM must not be described as tamper-proof. A hash chain is not a digital signature and does not provide non-repudiation. For stronger assurance, preserve signed manifests or audit checkpoints outside the evidence host.
