---
id: security-scanning
type: how-to
status: active
tags: [security, tooling]
---

# Security scanning

Run `./scripts/security-scan-local.sh` to scan this checkout locally with Semgrep and Trivy. Semgrep Community Edition uses the free `p/default` community rules with metrics disabled and one worker by default to fit constrained hosts; set `SEMGREP_JOBS` to change the worker count. The wrapper selects Semgrep's POSIX backend by default for environments where `io_uring` is unavailable; set `SEMGREP_EIO_BACKEND` to override it. The source stays on the machine. The rule pack is fetched from the public Semgrep Registry when it is missing or refreshed, so the first scan needs network access. For a disconnected run, set `SEMGREP_CONFIG` to a local rules directory and `SEMGREP_OFFLINE=1` after caching the Semgrep package. Semgrep documents this backend workaround in [issue 11836](https://github.com/semgrep/semgrep/issues/11836).

Semgrep runs on first-party supported source and security configuration, excluding `vendor/`; Go vulnerability and Trivy scans cover vendored dependencies separately. It defaults to one worker job for memory-limited environments; set `SEMGREP_JOBS` to change that. Trivy selects `secret` for source/config, `vuln` when dependency manifests or lockfiles are present, and `misconfig` for container, workflow, Kubernetes, Helm, or Terraform files.

The installed pre-commit hook runs Semgrep on staged source/config files. GitHub's repository default CodeQL setup scans Go, JavaScript/TypeScript, Python, and Actions; do not add a parallel advanced-setup workflow because GitHub rejects its SARIF uploads while default setup is enabled. GitHub-hosted workflows run `govulncheck`, Semgrep, Gitleaks, and Trivy on every main push and weekly schedule. They do not build or execute pull-request code, which keeps the security jobs within the organization's untrusted-code egress policy; merged code is scanned on `main`. The Trivy workflow scans repository manifests/configuration and builds then scans the Linux container image; fixable high and critical image CVEs fail the image scan.

Install the repository's local hooks with `./scripts/install-git-hooks.sh` to enable the staged Semgrep check.

`govulncheck` scans the shipped Go binary so it can analyze the exact built dependency set and avoid source-parser incompatibilities. For a local scan, build with `go build -mod=vendor -o /tmp/iptv-tunerr ./cmd/iptv-tunerr`, then run `go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 -mode=binary /tmp/iptv-tunerr`.

The installed `govulncheck` source mode currently panics inside its `golang.org/x/tools` SSA parser on this dependency graph. Do not interpret that panic as a clean scan; use binary mode, which completed successfully for the shipped binary.

The local identity leak check uses Python's standard library for case-insensitive fixed-string matching. It needs no jq, ripgrep, or privileged package installation. Files over 16 MiB fail closed. Dispatch it from `main` with `action=scan` and `runner_pool=hosted` to scan the selected commit.

Local scans report findings without failing by default. Set `SEMGREP_FAIL_ON_FINDINGS=1` or `TRIVY_EXIT_CODE=1` to make a local scan fail on findings. Trivy downloads its vulnerability and check databases automatically; use `TRIVY_OFFLINE=1` only after those databases are cached. The default timeout is 20 minutes for slow first downloads; set `TRIVY_TIMEOUT` to change it.

Run `./scripts/update-security-tools.sh` to refresh the local Semgrep package cache, pull the current Semgrep image, and refresh Trivy's database. Automated security scans use disposable GitHub-hosted runners, read-only repository permissions by default, and no project secrets.

See also
--------
- [Release channels](how-to/release-channels.md)
