# Evidence Handling Workflow

This document describes a repeatable workflow for using SEM during authorized security assessments, incident response, and digital-forensics work.

## 1. Before intake

Before importing evidence:

- Confirm that collection and handling are authorized.
- Follow the engagement's evidence policy and applicable legal requirements.
- Identify the source system, collector, collection method, and acquisition time in your external case record.
- Preserve the original acquisition output according to your organization's procedure.
- Work from a stable copy; avoid modifying the source while SEM imports it.
- Select a private SEM workspace and ensure adequate disk space.
- Record any source-side hash supplied by the acquisition process independently of SEM.

SEM records the content it receives. It does not acquire remote evidence or independently validate the acquisition process.

## 2. Initialize the case workspace

Set `SCARYNET_HOME` if a custom location is required, then initialize:

```sh
sem init
sem case create --title "IR-2026-001" --notes "Authorized incident response"
sem case list
```

Preserve the case ID in your incident or engagement tracking system.

## 3. Import each evidence file

For each file, use:

```sh
sem evidence add --case CASE_ID /path/to/evidence-file
```

Record the following output in the external case record:
- SEM evidence ID;
- case ID;
- original filename;
- SHA-256 digest;
- file size;
- import date/time as captured by your operational procedure.

SEM creates an internal UTC import timestamp and an audit event. For a defensible workflow, also document the collection context and any transfer details that SEM cannot know.

## 4. Independently compare hashes

If your acquisition process produced a source hash, compare it with the SHA-256 digest printed by SEM. A match supports byte-for-byte consistency between the supplied source file and the bytes SEM imported, assuming the source hash was computed over the same file version.

Do not treat a matching hash as proof of the source's identity, acquisition time, or legal admissibility. Preserve the source hash and its provenance separately.

## 5. Verify before access or transfer

Before using or transferring an evidence item:

```sh
sem evidence verify EVIDENCE_ID
```

If the check fails:
1. Stop relying on the stored object.
2. Do not overwrite or repair it in place.
3. Preserve the workspace and diagnostic output.
4. Notify the evidence custodian or incident lead.
5. Compare against an independently preserved copy and trusted digest.
6. Document all investigation and recovery actions outside the affected workspace.

## 6. Record custody actions

Record each material handover or handling action:

```sh
sem custody record --evidence EVIDENCE_ID --action received --note "Received by evidence custodian"
sem custody record --evidence EVIDENCE_ID --action transferred --note "Transferred to analyst under ticket IR-2026-001"
```

Use consistent action labels and concise factual notes. Include external handover references when appropriate. Do not put secrets or unnecessary personal information in notes.

SEM records the current OS username and UTC time. A local username may be shared or changed, and the system clock may be inaccurate. For higher assurance, use an organizational identity system and trusted time source, and preserve independently signed handover records.

## 7. Verify the audit history

```sh
sem audit list
sem audit
```

Retain the output in the engagement record. The audit hash chain can reveal certain modifications when compared with a trusted checkpoint, but a local attacker who controls the database can alter the local chain. Preserve periodic signed or otherwise trusted checkpoints outside the evidence host.

## 8. Export a working copy

When another analyst or tool needs a copy:

```sh
sem evidence export EVIDENCE_ID ./working-copy.bin
```

Choose a new destination path. SEM refuses to overwrite an existing destination, verifies the source before export, verifies the copied bytes, and records an export event.

Apply the same access controls, retention rules, and transfer documentation to the exported copy as to the original evidence.

## 9. Reconcile storage

At appropriate milestones and before closing an engagement:

```sh
sem storage check
```

Review all findings. Do not automatically delete orphaned objects or staging files: they may be relevant to an interrupted operation or recovery investigation. Preserve a copy before manual intervention.

## 10. Evidence record template

Use this template in your external case-management system. Do not store sensitive real evidence in public repositories.

| Field | Record |
| --- | --- |
| Engagement / case reference | Your external case reference |
| SEM case ID | ID printed by `sem case create` |
| SEM evidence ID | ID printed by `sem evidence add` |
| Original filename | Source filename |
| Source system / location | Documented acquisition origin |
| Collector | Verified collector identity |
| Collection method | Tool and procedure used |
| Collection time | Trusted or independently documented time |
| SHA-256 at source | Digest and provenance, if available |
| SHA-256 in SEM | Digest printed by SEM |
| Size | Bytes printed by SEM |
| Custody transfers | External handover records and SEM event references |
| Verification results | Date, operator, and output |
| Export details | Destination, recipient, and purpose |
| Backup / checkpoint reference | Independent storage location and verification |

## 11. Important limitations

SEM v1.0.0:
- does not collect data from remote systems;
- does not acquire disk images or memory by itself;
- does not perform malware analysis;
- does not authenticate the real-world identity of the operator;
- does not provide a trusted timestamp authority;
- does not provide digital signatures or non-repudiation;
- does not protect against a privileged attacker controlling the host, database, or filesystem;
- does not automatically repair storage inconsistencies.

For stronger assurance, combine SEM with a documented acquisition procedure, independent hash capture, controlled access, trusted time, external signed checkpoints, and independently verified backups.
