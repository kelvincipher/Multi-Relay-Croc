# Inspection before edits

Base branch: main
Base commit: da674cd826c1c18409fab8240e524e34cb632be1
Repository: https://github.com/kelvincipher/Multi-Relay-Croc.git
Source root: source/
Toolchain required and available: Go 1.27.3 linux/amd64.

CLI: source/src/cli/cli.go; send/receive call configureMultiRelay before public-relay discovery. Store, ssh, relay, help and version have independent paths.
Selection: source/src/cli/multirelay.go and source/src/multirelay/config.go. Existing priority flag, environment, installed YAML; absence retains legacy mode. YAML schema in request is accepted. Strict fingerprint includes password variable names but excludes their values.
Core: source/src/croc/croc.go loads config and resolves addresses. Relay.Password is used by control and data connections. Preserve those authentication call sites and protocol.
Passwords: existing golang.org/x/term dependency available. Current Options.RelayPassword can be remembered, so the new password must not enter that field. Bind it privately to a parsed in-memory configuration excluded from Options JSON.
Updates: source/src/cli/updatecheck.go checks schollz/croc; explicit updateCommand prepares the upstream updater. Default checks will be opt-in and update installation blocked in this fork.
Build: source/Makefile uses CGO_ENABLED=0, trimpath and stripped binaries. Existing Windows distribution uses croc_no_tailcat; use the established relay-only tag for both deliverables.
Minimum implementation: embed default YAML; extend loader with in-memory credential binding; pass optional parsed configuration into core; extend CLI selection and terminal password reader; default update checks off and block upstream installation. No transfer/frame/retry changes.
Tests: add CLI/default/parser coverage; existing multirelay, core, crypto, relay tests and local normal/kill-A/kill-B process demos. Baseline known failures in TESTING.md must be rechecked rather than assumed.
