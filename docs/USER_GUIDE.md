# Operator User Guide

This guide explains the normal local workflow for ScaryNet Evidence Manager (SEM) v1.0.0. It is written for authorized security assessments, incident response, and digital-forensics work.

> **Important:** SEM is an evidence-handling aid, not a forensic acquisition suite or a tamper-proof evidence vault. Read [Security](SECURITY.md) and the [Threat Model](THREAT_MODEL.md) before relying on it in an operational environment.

## 1. Understand the workflow

A typical SEM workflow is:

1. Install the binary for the operating system and CPU architecture.
2. Select a private workspace location and initialize it.
3. Create a case for the engagement or investigation.
4. Import evidence files into the case.
5. Verify imported evidence when needed.
6. Record custody events when evidence is handled or transferred.
7. Review and verify the audit history.
8. Run a read-only storage check.
9. Export a verified copy when another workflow needs the file.
10. Back up the workspace and preserve independent checkpoints.

SEM stores evidence objects by SHA-256 digest. Multiple evidence records with identical file content can reference the same stored object while retaining separate evidence IDs and case associations.

## 2. Open a terminal

- **Windows:** use PowerShell.
- **Linux:** use your normal shell, such as Bash.

The examples use `sem` for Linux/macOS shells and `sem.exe` for Windows PowerShell. Replace placeholder IDs and paths with values from your environment.

## 3. Choose and initialize a workspace

By default, SEM uses an operating-system user configuration directory under `scarynet/evidence-manager`.

You can override this with the `SCARYNET_HOME` environment variable.

### Linux

```sh
export SCARYNET_HOME="$HOME/sem-workspace"
sem init
```

### Windows PowerShell

```powershell
$env:SCARYNET_HOME = "$HOME\sem-workspace"
.\sem.exe init
```

The environment variable applies to the current shell session. Set it again in a new terminal, or configure it in your shell profile if you intentionally want a persistent custom location.

Choose a directory that is private to the operator account. Do not use a shared folder or cloud-synchronized directory unless its access controls, retention, and synchronization behavior have been assessed.

If you do not set `SCARYNET_HOME`, simply run:

```sh
sem init
```

Initialization creates the workspace and its SQLite database. It is safe to run initialization again when the workspace is already on a supported schema; SEM applies required versioned migrations and refuses unsupported newer schemas.

## 4. Create a case

A case groups related evidence for an investigation or authorized engagement.

```sh
sem case create --title "Engagement Alpha" --notes "Authorized assessment"
```

The command prints a generated case ID, title, and status. Save the case ID. You will need it when importing and listing evidence.

List existing cases:

```sh
sem case list
```

Cases are created with an open status. SEM v1.0.0 exposes case creation and listing; it does not provide a case-close command.

## 5. Import evidence

Import one regular file into an open case:

```sh
sem evidence add --case CASE_ID ./path/to/evidence.bin
```

Replace `CASE_ID` with the actual case ID. The final argument is the source file path.

During import, SEM:

- rejects symbolic-link sources and non-regular files;
- checks that the inspected file and opened file are the same file;
- copies the source into a staging file while calculating SHA-256;
- syncs the staged file;
- performs a best-effort check for ordinary source changes during the copy;
- places the object at a digest-derived path without overwriting an existing object;
- records evidence metadata and an audit event transactionally.

The output includes an evidence ID, case ID, original filename, SHA-256 digest, and size in bytes. Preserve the evidence ID and digest in your case notes or external records.

**Operator practice:** do not modify the source file while it is being imported. If the source is changing, preserve a stable acquisition copy first and import that copy.

## 6. List evidence

```sh
sem evidence list --case CASE_ID
```

The output includes each evidence ID, original filename, size, and SHA-256 digest. Use the evidence ID for verification, custody records, and export.

## 7. Verify evidence integrity

```sh
sem evidence verify EVIDENCE_ID
```

A successful check prints `PASS`, the evidence ID, recorded SHA-256 digest, and size.

If verification reports an integrity failure, stop using that object as a trusted source. Preserve the workspace as-is, make a forensic copy if your procedure allows, record the error, and investigate against an independent trusted copy or checkpoint. Do not overwrite the object manually.

A passing result means the current stored bytes match the digest recorded in the SEM workspace. It does not independently prove who collected the file or whether the original acquisition was valid.

## 8. Record chain-of-custody events

Record a handling or transfer event:

```sh
sem custody record --evidence EVIDENCE_ID --action transferred --note "Handed to analyst"
```

The `--evidence` and `--action` flags are required. The note is optional.

Use concise, factual notes. A useful note may identify the operational action, recipient role, transfer method, and an external ticket or handover reference. Do not put passwords, access tokens, or unnecessary personal data in notes.

SEM records the current operating-system username as the actor and a UTC timestamp. These values are useful operational metadata, but they are not independently authenticated identity proof or a trusted timestamp.

The action value is operator-defined text (up to 64 characters); choose consistent terms within your team, such as `received`, `transferred`, or `reviewed`.

## 9. Review and verify the audit history

List events:

```sh
sem audit list
```

Verify the full event chain:

```sh
sem audit
```

The verifier checks contiguous sequence numbers, previous-event hash links, and each event hash. A successful result reports how many events were verified.

The audit history is designed to be append-only under ordinary database operations. SQLite triggers reject ordinary updates and deletes to audit rows. This is not protection against a privileged attacker who can alter the database file or schema.

## 10. Check storage health

```sh
sem storage check
```

This command is read-only. It reports:

- referenced and verified objects;
- valid objects that are not referenced by metadata (orphans);
- corrupt objects or database path mismatches;
- missing objects referenced by metadata;
- files remaining in the staging directory.

Corrupt or missing objects cause the command to return an error. Orphaned objects and staging files are reported for operator review. SEM does not automatically delete, repair, or restore files.

Preserve a separate copy before attempting any manual recovery.

## 11. Export evidence

Export a verified copy to a destination that does not already exist:

```sh
sem evidence export EVIDENCE_ID ./exported-evidence.bin
```

SEM verifies the stored object first, creates the destination exclusively (no overwrite), hashes the copied bytes, syncs the output, and records an export audit event. If the destination already exists, choose a new path; SEM will not replace it.

The export command is intended to produce a verified working copy. Preserve the original evidence object and your independent backups.

## 12. Inspect build information and help

```sh
sem version
sem --help
sem case --help
sem evidence --help
sem custody --help
sem audit --help
sem storage --help
```

The version output includes the embedded version, source commit, and build date.

## 13. End-of-session checklist

- [ ] Verify evidence that was accessed or transferred.
- [ ] Record all material custody actions.
- [ ] Run `sem audit` and retain the output in the engagement record.
- [ ] Run `sem storage check` and investigate reported inconsistencies.
- [ ] Back up the workspace using a consistent, documented procedure.
- [ ] Preserve independent copies of critical hashes and audit checkpoints.
- [ ] Protect exported evidence with the same access controls as the source.
- [ ] Do not commit evidence, workspace databases, credentials, or client data to source control.

## Related documentation

- [Installation](INSTALLATION.md)
- [Command Reference](COMMAND_REFERENCE.md)
- [Evidence Workflow](EVIDENCE_WORKFLOW.md)
- [Operations and Backup](OPERATIONS.md)
- [Architecture](ARCHITECTURE.md)
- [Security Policy](SECURITY.md)
- [Threat Model](THREAT_MODEL.md)
- [Operator Acceptance](ACCEPTANCE.md)
