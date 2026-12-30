## Summary

Describe the change and the problem it solves.

## Change type

- [ ] Bug fix
- [ ] Feature
- [ ] Documentation
- [ ] Refactoring
- [ ] Build / CI

## Security and integrity impact

Describe effects on evidence handling, hashing, audit events, storage safety, filesystem behavior, and failure recovery. State why existing guarantees are preserved.

## Validation

- [ ] gofmt
- [ ] go mod tidy
- [ ] go test ./...
- [ ] go vet ./...
- [ ] go test -race ./...
- [ ] Relevant Windows/Linux acceptance checks
- [ ] Documentation updated

List exact commands and results. Do not include real evidence or sensitive logs.

## Compatibility and migration

Describe CLI, workspace schema, platform, and release compatibility impacts.

## Checklist

- [ ] Focused change with no unrelated edits
- [ ] Tests cover success and failure paths
- [ ] No secrets, real evidence, customer data, or generated binaries committed
- [ ] Security limitations are documented honestly
