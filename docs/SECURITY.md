# Security Policy

## Authorized use

Use SEM only to manage evidence that you are legally authorized to collect and process.

## Reporting a vulnerability

Do not publish sensitive vulnerability details in a public issue. Contact the maintainers privately through the security contact listed in the repository profile or website.

Include the affected version, operating system, reproduction steps, and potential impact. Do not include real client evidence or personal data.

## Evidence handling

- Treat evidence as sensitive data.
- Restrict access to the workspace and backups. On POSIX systems, SEM creates the database with mode 0600 and tightens an existing database file to 0600. SEM-managed workspace, evidence, object-store, and staging directories are created with mode 0700; existing directories with group/other access are rejected rather than silently changed. On Windows, access is controlled by inherited ACLs. Keep custom workspace directories private and verify their ACLs manually; SEM does not rewrite existing directory ACLs.
- Do not commit evidence, databases, secrets, or client data to source control.
- Verify exported copies before transfer.
- Stored evidence verification validates the recorded SHA-256 identifier and requires its database path to match the canonical digest-derived object path before opening the file; it also rejects symlinks and non-regular files. Audit verification checks event sequence continuity and hash links.
- Keep independent backups and test restoration.
