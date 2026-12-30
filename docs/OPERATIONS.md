# Operations, Backup, and Recovery

This document covers day-to-day workspace administration for SEM v1.0.0.

## 1. Workspace location

SEM uses `SCARYNET_HOME` when set. Otherwise, it selects a platform-specific user configuration directory under `scarynet/evidence-manager`.

Keep the workspace:
- under an account-controlled directory;
- on a filesystem with reliable local file semantics;
- outside public web roots and source-control repositories;
- outside shared or synchronized folders unless those systems have been assessed;
- on storage with sufficient capacity and an appropriate backup policy.

Do not manually move individual files inside the workspace.

## 2. Workspace contents

The managed workspace contains:

| Path | Purpose |
| --- | --- |
| `sem.db` | SQLite database containing cases, evidence metadata, schema migrations, and audit events |
| `evidence/sha256/` | Content-addressed evidence objects, named by SHA-256 digest |
| `staging/` | Temporary files used during evidence imports |

Treat the database and object store as one logical unit. A database-only backup cannot restore evidence bytes, and an object-store-only backup cannot restore the metadata that associates objects with cases.

## 3. Access control

### Linux and other POSIX systems

SEM creates managed directories with owner-only permissions and the database file with owner read/write permissions. Existing managed directories with unsafe group/other access are rejected rather than silently changed.

The operating-system account and administrators remain trusted. Restrictive file modes do not protect against root or an attacker controlling the account.

### Windows

Workspace access is governed by inherited Windows filesystem ACLs. SEM does not rewrite Windows ACLs. Keep the workspace under a user-private directory and review the ACLs of the workspace and its parent.

Do not assume that placing a workspace under a directory named "private" makes it private; inspect the actual access-control entries.

## 4. Backup strategy

SEM v1.0.0 does not include a built-in backup command. Use an organization-approved backup mechanism.

A safe backup should capture a consistent copy of:
- `sem.db`;
- the complete `evidence/sha256/` directory;
- any operational records and external manifests associated with the workspace.

The `staging/` directory may contain incomplete imports. Review it rather than treating its contents as completed evidence.

### Recommended backup procedure

1. Stop SEM processes that may be writing to the workspace.
2. Run `sem audit` and `sem storage check`; retain the outputs.
3. Close active terminals or processes using the workspace.
4. Copy the complete workspace as a unit using a backup tool that preserves file contents and appropriate metadata.
5. Store the backup separately from the source host and protect it with access controls and encryption appropriate to the evidence.
6. Record the backup date, operator, destination, and verification results outside the workspace.
7. Periodically restore a backup into an isolated location and verify it before relying on the backup process.

For environments that cannot stop writers, use a backup mechanism that provides an application-consistent SQLite backup. Do not assume that copying a live database file while writes are occurring produces a consistent backup.

## 5. Verify a backup

Restore the backup into an isolated directory, then point SEM to that directory.

Linux:

```sh
export SCARYNET_HOME="/path/to/restored-workspace"
sem audit
sem storage check
```

Windows PowerShell:

```powershell
$env:SCARYNET_HOME = "D:\Restored\sem-workspace"
.\sem.exe audit
.\sem.exe storage check
```

A successful audit check verifies the local event sequence and hash links. A successful storage check verifies referenced objects and reports storage anomalies. Compare critical digests with independently preserved trusted manifests or checkpoints as well.

Never test recovery by overwriting the only original workspace.

## 6. Recovery from a failed integrity check

If `sem evidence verify` or `sem storage check` reports corruption or missing data:

1. Stop write activity against the affected workspace.
2. Preserve the current workspace and diagnostic output.
3. Make a separate copy before any recovery attempt.
4. Identify the affected evidence ID and digest.
5. Compare against a separately stored backup or independently acquired source.
6. Restore into a separate recovery workspace using your documented process.
7. Run `sem init` only if required for a supported schema migration; do not use initialization as a repair tool for corrupted evidence.
8. Run `sem audit`, `sem storage check`, and `sem evidence verify` against the recovered copy.
9. Document the source of the restored bytes, the verification performed, and any remaining uncertainty.

Do not manually rename arbitrary files into the object store. The object filename must match the content's SHA-256 digest, and metadata must reference the correct canonical path.

## 7. Orphaned objects and staging files

A valid object not referenced by the database is reported as orphaned. A file in staging is reported for review. These may result from interrupted operations or other workspace changes.

SEM intentionally does not delete these files automatically. Preserve them until an operator has determined their origin and whether they are needed for recovery.

## 8. Schema upgrades

SEM stores a schema version and applies versioned migrations during initialization. It refuses to open a workspace created by a newer unsupported schema version.

Before upgrading:
- preserve a complete backup;
- review the release notes and migration documentation;
- test the upgrade against a copy of the workspace;
- verify cases, evidence, audit history, and storage after migration.

Do not manually edit the schema version or remove migration records.

## 9. Retention and disposal

SEM does not implement evidence retention schedules or secure deletion. Follow your organization's legal hold, privacy, retention, and disposal requirements.

Deleting files from a filesystem may not securely erase them from snapshots, backups, SSD remapping, or synchronized copies. Treat disposal as a separate controlled process.

## 10. Operational checklist

- [ ] Workspace path and ACLs are documented.
- [ ] Workspace is excluded from public source-control commits.
- [ ] Backup covers both database and object store.
- [ ] Backups are stored separately and access-controlled.
- [ ] Restore tests are performed periodically.
- [ ] Audit and storage checks are retained.
- [ ] Critical hashes and audit checkpoints are preserved independently.
- [ ] Recovery is performed on a copy, never the only original.
- [ ] Retention and disposal follow organizational policy.

## Related documentation

- [User Guide](USER_GUIDE.md)
- [Evidence Workflow](EVIDENCE_WORKFLOW.md)
- [Security Policy](SECURITY.md)
- [Threat Model](THREAT_MODEL.md)
- [Architecture](ARCHITECTURE.md)
