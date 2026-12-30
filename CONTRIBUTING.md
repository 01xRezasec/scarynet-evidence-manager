# Contributing to ScaryNet Evidence Manager

Thank you for considering a contribution to SEM.

## Project scope

SEM is a local-first command-line tool for evidence metadata, content integrity checks, custody-event recording, and storage reconciliation. Contributions should preserve its conservative, auditable behavior.

Before proposing a substantial feature, open an issue describing the problem, intended users, threat-model implications, and compatibility impact.

## Development setup

Requirements:
- Go 1.26 or newer;
- Git.

```sh
git clone https://github.com/01xRezasec/scarynet-evidence-manager.git
cd scarynet-evidence-manager
git switch feat/evidence-manager-v1-foundation
go mod tidy
go test ./...
go vet ./...
```

Run formatting before submitting:

```sh
gofmt -w .
go mod tidy
go test ./...
go test -race ./...
```

Do not commit generated binaries, local workspaces, evidence samples containing real data, credentials, or customer information.

## Engineering expectations

- Prefer the Go standard library unless a dependency has a clear technical justification.
- Keep the CLI behavior explicit and predictable.
- Never silently overwrite evidence objects or exported destinations.
- Preserve read-only behavior for diagnostic commands.
- Treat filesystem paths, symbolic links, concurrent modification, partial writes, and crash recovery as security-sensitive.
- Do not weaken hash verification, audit-chain validation, or storage reconciliation to make tests pass.
- Document assumptions, failure modes, and limitations.
- Add tests for normal behavior, errors, boundary conditions, and relevant adversarial cases.
- Avoid claiming that a local hash chain is tamper-proof or provides legal admissibility.

## Pull requests

1. Create a focused branch from the current development branch.
2. Keep changes scoped to one logical concern.
3. Add or update tests and documentation.
4. Run formatting, tests, vet, and race tests where applicable.
5. Explain the problem, implementation, security impact, test evidence, and compatibility considerations in the PR.
6. Do not include unrelated formatting or generated files.

All changes are reviewed before integration. Opening a pull request does not imply acceptance.

## Security issues

Do not publish exploitable vulnerability details in a public issue. Follow [SECURITY.md](docs/SECURITY.md) for responsible reporting.

## License

By contributing, you agree that your contributions are provided under the project's MIT License.
