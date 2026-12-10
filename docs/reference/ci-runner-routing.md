---
id: ref-ci-runner-routing
type: reference
status: stable
tags: [reference, ci, security]
---

# CI runner routing

Compatible GitHub-hosted runners are the default for build, test, scan,
packaging, release, and delivery jobs. Linux jobs use `ubuntu-latest`; native
Windows jobs use `windows-latest`. Public pull-request jobs have minimal token
permissions and do not receive secrets.

Private ephemeral JIT runners are reserved for work that needs hardware,
network, storage, or tooling unavailable on a compatible hosted runner. Queue
pressure or convenience alone does not justify routing a job to private JIT.
If a required private capability is unavailable, skip or fail only that lane
while continuing independent hosted work.

Release workflows run from the protected `main` definition, check that the
requested version tag is the newest stable tag on `main`, and use the same tag
for all publishers. Do not add a private runner selector to a hosted job.
`./scripts/verify` remains the local verification entrypoint.

See also
--------
- [Verification commands](../../memory-bank/commands.yml)
- [Testing and supervisor config](testing-and-supervisor-config.md)
