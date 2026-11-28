# Manual acceptance: new single-executable distribution

Use the new executable on both peers. The maintainer must have both cloud relay processes running with the existing private server password and permit TCP 19009/19010. Use an ordinary regular file larger than 32,768 bytes. Obtain the private relay access password separately; never send it in screenshots, logs or command arguments. These steps are checks to run, not claims of completed cloud or Windows testing.

## Windows sender and receiver

1. Download `croc.exe` to each machine; open PowerShell in its folder. Check its SHA-256 against the supplied checksum:

   ```powershell
   Get-FileHash .\croc.exe -Algorithm SHA256
   ```

2. Sender:

   ```powershell
   .\croc.exe send "file.zip"
   ```

3. Enter the relay access password. Confirm that no password characters appear and that the terminal works normally afterward. Share the generated transfer code privately with the receiver.
4. Receiver, from the intended destination folder containing its executable:

   ```powershell
   .\croc.exe
   ```

5. Enter the relay password, then the received transfer code at `Enter receive code:`. Accept the transfer. Confirm success at both ends and compare:

   ```powershell
   Get-FileHash .\file.zip -Algorithm SHA256
   ```

CMD may use `croc.exe send "file.zip"` and `croc.exe`. Neither command needs WSL or Go. Repeat using a Windows sender and Linux receiver, then a Linux sender and Windows receiver. Test in native CMD and PowerShell, including the hidden prompt and Ctrl-C.

## Linux sender and receiver

1. Download `croc`, then run once:

   ```sh
   chmod +x ./croc
   sha256sum ./croc
   ```

2. Sender:

   ```sh
   ./croc send file.zip
   ```

3. Enter the hidden relay password and privately share the generated transfer code.
4. Receiver, from its destination directory:

   ```sh
   ./croc
   ```

5. Enter the hidden relay password, enter the transfer code and accept. Check success and compare on both machines:

   ```sh
   sha256sum file.zip
   ```

## Failure and compatibility checks

Use a clean client configuration directory or temporarily move any previously installed custom `multirelay.yaml`; existing custom files intentionally override the embedded pair. Clear any prior `CROC_MULTIRELAY_CONFIG`, `CROC_REMOTE_RELAY_PASS`, `CROC_RELAY` and `CROC_RELAY6` from the test shell if checking the completely fresh ordinary-user workflow. No environment setup is needed on a fresh machine.

- Run `./croc --help`, `./croc --version`, `./croc relay --help` (Windows: `.\croc.exe ...`). None should ask for a relay password. Check help lists `--multirelay-config` and `--single-relay`.
- Press Ctrl-C at the relay-password prompt. The command should exit and terminal echo should work. Repeat with empty input and EOF; no transfer should authenticate with an empty/default password.
- Enter an incorrect relay password. The transfer should fail without revealing that password or connecting through the public Croc relay. The finite setup watchdog can delay the final pool-exhaustion error, especially while the other peer waits.
- In a disposable test shell without credentials, use `./croc < /dev/null` (CMD: `croc.exe < NUL`). It should immediately explain that an interactive terminal or `CROC_REMOTE_RELAY_PASS` is required. Do not type the credential in process arguments to automate this check.
- Supply `--multirelay-config missing.yaml`. It must return a configuration error, without asking for the built-in password or switching to public Croc.
- Use matching custom YAML and its existing environment credentials on both clients. Verify that the built-in prompt does not appear and the custom pool transfers correctly. Use different per-relay credentials if that deployment supports them.
- `./croc --single-relay --help` works. With matching legacy peers, explicit `--relay` continues selecting legacy mode when no custom pool is installed/selected. `--single-relay` with an explicit custom config must be rejected.
- `./croc update` and `./croc upgrade` return a manual-update explanation and do not replace the executable. Ordinary transfers do not request upstream updates. `update --check` is an optional upstream-only information request.
- During an authorized maintenance window, stop one cloud relay during a sufficiently large transfer. The one-pair default should end with an error and no public fallback; restart the existing relay afterward. A custom disjoint backup pool can exercise verified-chunk preservation through the local normal/kill-A/kill-B demos instead.
- Test a 32,768-byte nonempty file: it must retain the existing minimum-size rejection. Test a larger file and an empty file separately. Do not treat a partial destination file from a failed attempt as complete.

See `USABILITY_IMPLEMENTATION.md` for the exact automated checks actually performed and their limitations.
