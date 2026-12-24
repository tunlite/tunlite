## Summary

<!-- What does this PR change, and why? -->

## Related issue

<!-- e.g. Closes #123 — or "none" -->

## Compatibility and risk

<!-- Describe CLI/JSON, security and platform impact. For shared data or services,
identify the owner of each field, defaults, old/new read and write behavior,
rejection before side effects, concurrent edits and rollback. Explain N/A. -->

## Verification

<!-- List exact checks and evidence. For relevant rows in docs/VERSIONING.md,
give the builds, platform, data and service outcomes. Mark pending candidate
or hardware checks separately. Do not claim checks that were not run. -->

## Checklist

- [ ] Go tests pass locally (`go test ./...`, `go test -race ./...`, `go vet ./...`)
- [ ] Added or updated tests for the change
- [ ] No unnecessary runtime dependencies were added
- [ ] Updated README / docs if behavior or commands changed
- [ ] Updated Schema / Capability / Agent Skill contracts when machine behavior changed
- [ ] Reviewed applicable coexistence checks in CONTRIBUTING.md and linked regression tests or explained why they do not apply
- [ ] Documented migration and rollback when data or native services changed
- [ ] Confirmed no credentials, private hosts, customer data, binaries, or build output were committed
- [ ] PR title follows Conventional Commits and the branch contains one coherent change
