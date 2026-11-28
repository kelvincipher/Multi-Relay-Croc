# Single-executable usability update

Implemented against repository `https://github.com/kelvincipher/Multi-Relay-Croc.git`, branch **main**, exact base commit **da674cd826c1c18409fab8240e524e34cb632be1**. No remote push or release was performed. Existing tracked binaries in `bin/` were not overwritten. The build retains version `11.6.6`; use the supplied SHA-256 values to identify this candidate precisely.

Ordinary clients now run `./croc send file.zip` / `./croc` on Linux or `.\croc.exe send "file.zip"` / `.\croc.exe` on Windows. They automatically select the embedded primary pair and reuse `CROC_REMOTE_RELAY_PASS` when nonempty, otherwise prompt for a hidden relay access password. The receive-code prompt and transfer-code generation remain unchanged. There is no credential persistence, alias, wrapper, installer, remote config service or new dependency.

## Implementation and precedence

`src/multirelay/defaults.yaml` centralizes the public Google Cloud endpoints, relay order, ports and password variable name. Standard Go embedding feeds the existing strict parser, validator and fingerprint code. A private runtime password binding is cloned onto the parsed pool, preserved by endpoint resolution, excluded from JSON/YAML/fingerprints and redacted when formatted. Existing control/data authentication continues calling `Relay.Password`; no protocol call sites were changed.

The CLI passes the parsed pool through `Options.MultiRelayPool`, excluded from remembered JSON. The built-in password never enters the legacy `Options.RelayPassword`, avoiding its existing save/command-printing path. No `os.Setenv`, temp configuration, password argument or plaintext credential file is introduced. Only the public embedded YAML is compiled into the executable; no production relay password was supplied, read or embedded.

Explicit flag > configuration environment > installed YAML > built-in pair, unless an intentional legacy route/mode is selected. Custom pools retain existing per-relay environment resolution, including different passwords. Their invalid/missing configurations remain errors. Existing explicit relay, local/IP, no-multi, QR and DERP options retain legacy behavior when no custom pool is selected; remembered legacy addresses/modes also remain effective. New `--single-relay` explicitly selects legacy operation and ignores an installed pool, while conflicting explicit custom-pool selections fail. The program does not automatically opt into legacy mode when a built-in selection fails.

The hidden reader uses the existing `golang.org/x/term` line editor. It enters hidden terminal mode before its blocking read and restores terminal state before returning after success, EOF, an input error or cancellation. Input editing never writes password characters. A nonterminal without credentials gets an immediate error naming the interactive-terminal and automation-environment alternatives. As with the existing receive-code input helper, cancellation can leave one blocked reader until the CLI process exits; the terminal has already been restored. Wrong passwords are rejected by the existing relay protocol and finite pair-exhaustion behavior; the application does not repeatedly reprompt or change credentials automatically.

Upstream update notices are opt-in by default. An older remembered `NoUpdateCheck:false` cannot accidentally enable them; explicit opt-ins remain functional. `croc update` / `upgrade` installation is blocked, and upstream notices now direct users to this fork's maintainer. Read-only `update --check` and the existing registration compatibility operation remain available. The separate upstream updater program is not distributed with this candidate.

No chunking, encryption, ordering, matching, retry, integrity, admission-control, relay-server or verified-chunk preservation mechanism was redesigned. The core accepts an optional in-memory configuration and explicit CLI legacy bypass; the authenticated transfer path is unchanged.

## Automated validation actually performed

Go **1.27.3**, Linux AMD64. The normal distribution uses established `croc_no_tailcat` relay-only builds with CGO disabled. No Go module or dependency version changed.

| Check | Result | Evidence |
|---|---|---|
| Focused race run: defaults, authentication, existing Multi-Relay security/transfer/failover tests, CLI update behavior and Linux terminal handling | PASS, all three selected packages | `docs/usability/test-results/race-focused-final.log` |
| Additional race run after final test additions: custom flag precedence, actual remembered-file exclusion, unreachable in-memory pool, password terminal cases and update tests | PASS | `docs/usability/test-results/final-additional.log` |
| Default build (without relay-only tag), focused CLI/core/config tests | PASS | `docs/usability/test-results/default-build-focused.log` |
| Repository-wide relay-only tests with four baseline-confirmed environment exclusions | PASS: 34 tested packages; 3 packages without tests | `docs/usability/test-results/full-regression-final.log` |
| Final Linux executable: help/version/update safeguards, noninteractive send/receive errors, hidden password prompts, empty input and Ctrl-C restoration | PASS: 12 black-box checks | `docs/usability/test-results/binary-smoke.json` |
| Separate CLI processes: ordinary local custom-pool transfer | PASS, 262,148 bytes, SHA-256 matched | `docs/usability/test-results/demo-normal.log` |
| Separate CLI processes: terminate primary Relay A; resume with backup | PASS, 8,388,612 bytes, SHA-256 matched | `docs/usability/test-results/demo-a.log` |
| Separate CLI processes: terminate primary Relay B; resume with backup | PASS, 8,388,612 bytes, SHA-256 matched | `docs/usability/test-results/demo-b.log` |
| Linux AMD64 static binary | Build PASS; runtime checks above PASS | `docs/usability/test-results/build-linux-final.log` (empty log means no build diagnostics) |
| Windows AMD64 executable | Cross-compile PASS; runtime not tested | `docs/usability/test-results/build-windows-final.log` |

The local in-memory-pool tests use the built-in schema with endpoint addresses replaced by loopback fixtures and no environment password. They verify successful authentication, wrong-password rejection, unreachable relays without legacy fallback, invalid configuration rejection and explicit-file precedence. They do not claim a cloud transfer. Configuration tests confirm A/B order, existing validation, credential-independent fingerprints, credential preservation after Resolve and no credential serialization. CLI tests cover ordinary send/receive selection, flag/environment/installed-pool overrides, env reuse, empty input/errors/cancellation, noninteractive failure, unaffected help/version/relay commands, explicit legacy modes and blocked update installation.

Linux PTYs exercise actual hidden console input, password editing, Ctrl-C, EOF, external context cancellation, reader errors and terminal restoration. Final binary smoke checks confirm the exact short send/receive commands reach the hidden prompt without a YAML file or credential environment variable. The subsequent empty/canceled input is rejected before contacting the cloud relays.

Delivered log files normalize ANSI escapes, indentation and trailing whitespace for review; test names, commands and outcomes remain unchanged.

### Exact test commands

Run from `source/` using Go 1.27.3:

```sh
go test -race -tags croc_no_tailcat ./src/multirelay ./src/croc ./src/cli -run 'TestBuiltin|TestMultiRelay|TestRelayPasswordTerminal|TestNoUpdateCheck|TestFailedSendAndReceiveRunDeferredVersionNotice' -count=1
go test -race -tags croc_no_tailcat ./src/cli ./src/croc -run 'TestMultiRelayCustomFlag|TestMultiRelayInMemoryUnreachable|TestRelayPasswordTerminal|TestUpdate|TestNoUpdateCheck|TestTransferVersion|TestForcedTransfer|TestFailedSend' -count=1
go test ./src/cli ./src/croc ./src/multirelay -run 'TestBuiltin|TestMultiRelay|TestRelayPasswordTerminal' -count=1
go test -tags croc_no_tailcat ./... -skip '^(TestStoreCommandUploads|TestLocalIP|TestHalfClose|TestTailcat)$' -count=1 -timeout 5m
```

The CLI demos used the final Linux executable with `scripts/multirelay/demo.py --binary /path/to/croc`, then `--kill a` and `--kill b`. Proxy environment variables were unset for these loopback-only demos. Their custom local pool/fixture credentials are part of the preexisting script. No production credentials were used.

### Baseline-confirmed exclusions

An initial wider run failed on the environment-dependent `internal/tailcat` tests as well as the previously recorded CLI/utils failures. All four named exclusions were reproduced on an untouched detached worktree at the exact base commit:

- `TestStoreCommandUploads`: four subcases return `upstream failure` in this environment. Root cause was not established; not changed by this update.
- `TestLocalIP`: cannot obtain the expected local route/address in this environment.
- `internal/tailcat.TestHalfClose` and `internal/tailcat.TestTailcat`: netlink routing access is denied (`operation not permitted`).

See `baseline-known-failures.log`, `baseline-tailcat.log` and the initial `full-regression.log`. No tests were deleted or rewritten to conceal these failures. The final broad result is **the suite with these explicit exclusions**, not an unqualified `go test ./...` pass.

## Builds, checksums and delivery

Both final executables were built to new output directories, after focused validation, using:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath -tags netgo,osusergo,croc_no_tailcat -ldflags='-s -w -buildid=' -o dist/linux-amd64/croc .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -tags netgo,osusergo,croc_no_tailcat -ldflags='-s -w -buildid=' -o dist/windows-amd64/croc.exe .
```

Linux is a stripped, statically linked ELF AMD64 binary; no extra runtime library is needed. Windows is a PE32+ AMD64 console executable and has only been cross-compiled, not run under Windows or Wine.

```text
615bb9936f2ac483de29c7c32ccccb35389c191bb90f5e5322aac1c60b6aa406  croc
0755927d38f3e15a29acce9b36061963d946fe544d61214cedf6c718dfd6fdc7  croc.exe
```

The changed-files ZIP contains complete repository-relative files. Extract/overlay at the root of a checkout of the base repository. It includes updated README/setup/testing documents, source, meaningful automated tests, this implementation record, a complete file manifest and supporting test logs. `docs/usability/changes.patch` supplies the corresponding diff for review. Binaries and `SHA256SUMS.txt` are separate downloads; ordinary users only need their operating system's executable.

For manual native Windows/Linux testing and cloud acceptance, follow [MANUAL_ACCEPTANCE.md](MANUAL_ACCEPTANCE.md). For ordinary use, custom configuration and rebuilding after an IP change, follow [SETUP_GUIDE.md](SETUP_GUIDE.md).

## Execution limits and deployment facts

The new Windows executable has not been runtime-tested. The owner reported older Linux-to-Windows and Windows-to-Windows transfers; those results do not validate this update. The private production relay password was unavailable, so no new authenticated Google Cloud transfer was attempted. No cloud service, firewall, IP reservation, DNS, systemd unit or server deployment was changed.

The built-in configuration has one primary pair only and uses ephemeral IPs. Both relay services must remain running; a changed IP requires editing `src/multirelay/defaults.yaml` and distributing rebuilt executables to both peers. The automatic failover demos use local backup fixtures; no cloud backup exists or was added. Nonempty files must still be larger than 32,768 bytes. Empty files remain supported through metadata; symlinks remain unsupported. Verified chunk state remains in process memory, and restarting a client does not restore it.

The complete added/modified file list is [docs/usability/changed-files.txt](docs/usability/changed-files.txt). The implementation map recorded before edits is [docs/usability/INSPECTION.md](docs/usability/INSPECTION.md).
