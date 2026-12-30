# Command Reference

This page documents the commands and flags implemented in SEM v1.0.0. For the end-to-end workflow, see the [User Guide](USER_GUIDE.md).

## Global commands

### `sem --help`

Displays root command help and available subcommands.

### `sem version`

Prints:
- application version;
- source commit embedded at build time;
- build timestamp.

### `sem init`

Initializes the workspace selected by `SCARYNET_HOME` or the platform's default user configuration path. Creates the SQLite database and managed directories, and applies supported schema migrations.

No positional arguments or flags are defined for this command in v1.0.0.

## Case commands

### `sem case create`

Creates a new open case.

```sh
sem case create --title "Incident 2026-001" --notes "Initial triage"
```

| Flag | Required | Meaning |
| --- | --- | --- |
| `--title` | Yes | Human-readable case title; must not be empty |
| `--notes` | No | Optional case notes |

The command prints the generated case ID. Save it for evidence intake.

### `sem case list`

Lists cases, newest first. The output includes case ID, status, title, and creation timestamp.

No flags are defined.

## Evidence commands

### `sem evidence add`

Imports one regular file into an open case.

```sh
sem evidence add --case CASE_ID ./evidence.bin
```

| Argument / flag | Required | Meaning |
| --- | --- | --- |
| `--case CASE_ID` | Yes | ID of the target open case |
| `PATH` | Yes | Exactly one source file path |

The command rejects symlink sources and non-regular files. It stages the content, calculates SHA-256, and stores the object under its digest-derived path without overwriting an existing object. It prints the evidence ID, case ID, original filename, digest, and size.

### `sem evidence list`

Lists evidence associated with one case.

```sh
sem evidence list --case CASE_ID
```

| Flag | Required | Meaning |
| --- | --- | --- |
| `--case CASE_ID` | Yes | Case whose evidence records should be listed |

### `sem evidence verify`

Recalculates the digest of the stored evidence object and checks it against the recorded digest and canonical storage path.

```sh
sem evidence verify EVIDENCE_ID
```

| Argument | Required | Meaning |
| --- | --- | --- |
| `EVIDENCE_ID` | Yes | Evidence record ID |

A passing result prints `PASS`, the evidence ID, SHA-256, and size. An integrity mismatch returns an error.

### `sem evidence export`

Verifies and exports evidence to a new destination.

```sh
sem evidence export EVIDENCE_ID ./exported-copy.bin
```

| Argument | Required | Meaning |
| --- | --- | --- |
| `EVIDENCE_ID` | Yes | Evidence record ID |
| `DESTINATION` | Yes | Destination file path; must not already exist |

The source object is verified before copying. The copied bytes are hashed and checked, the output is synced, and an export event is recorded. Existing destinations are never overwritten.

## Chain-of-custody commands

### `sem custody record`

Records an operator-defined custody action for an evidence record.

```sh
sem custody record --evidence EVIDENCE_ID --action transferred --note "Handed to analyst"
```

| Flag | Required | Meaning |
| --- | --- | --- |
| `--evidence` | Yes | Evidence record ID |
| `--action` | Yes | Action label; maximum 64 characters |
| `--note` | No | Optional note; maximum 4096 characters |

The actor is taken from the current operating-system account when available. The event timestamp is recorded in UTC. These fields are operational metadata, not independently authenticated identity or trusted timestamp evidence.

## Audit commands

### `sem audit`

Verifies the audit event sequence and hash chain. It checks contiguous sequence numbers, previous-event hash links, and event hashes.

A successful command reports the number of verified events.

### `sem audit list`

Lists audit and custody events in sequence order. Output includes sequence, event type, event ID, subject, actor, timestamp, payload, and event SHA-256 hash.

No flags are defined for either audit command in v1.0.0.

## Storage commands

### `sem storage check`

Runs a read-only reconciliation of database references, content-addressed objects, and staging files.

It reports:
- referenced objects;
- verified objects;
- valid orphaned objects;
- corrupt objects or path mismatches;
- missing referenced objects;
- staging files requiring review.

The command does not change or delete files. Corrupt or missing objects cause a non-zero error result; reported orphans and staging files require operator review.

## Environment variable

### `SCARYNET_HOME`

Overrides the default workspace directory.

Linux:

```sh
export SCARYNET_HOME="$HOME/sem-workspace"
```

Windows PowerShell:

```powershell
$env:SCARYNET_HOME = "$HOME\sem-workspace"
```

The variable must be set in the environment where SEM is executed.

## Command help

Use Cobra-generated help for a quick local reference:

```sh
sem --help
sem case --help
sem case create --help
sem evidence --help
sem evidence add --help
sem evidence verify --help
sem evidence export --help
sem custody --help
sem custody record --help
sem audit --help
sem storage --help
```

## Current v1.0.0 scope

SEM v1.0.0 does not implement case deletion or closure, evidence deletion, bulk import, remote collection, user/role management, a web interface, automated malware analysis, or automatic storage repair. Do not assume these capabilities exist.
