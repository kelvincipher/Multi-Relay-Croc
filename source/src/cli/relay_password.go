package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

const remoteRelayPasswordEnv = "CROC_REMOTE_RELAY_PASS"

func resolveRelayPassword(ctx context.Context, getenv func(string) string, prompt func(context.Context) (string, error)) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if password := getenv(remoteRelayPasswordEnv); password != "" {
		return password, nil
	}
	password, err := prompt(ctx)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if password == "" {
		return "", errors.New("relay password must not be empty; enter the private relay access password, not the transfer code")
	}
	return password, nil
}

func promptRelayPassword(ctx context.Context) (string, error) {
	if os.Stdin == nil || !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", errors.New("relay password required: run croc in an interactive terminal, or provide CROC_REMOTE_RELAY_PASS for automation")
	}
	return readRelayPassword(ctx, os.Stdin, os.Stderr)
}

// MakeRaw happens before starting the blocking read, so cancellation can always
// restore the original console state, including echo, before returning. The
// existing x/term line editor handles hidden input, backspace, EOF and Ctrl-C on
// native Windows and Unix. Like utils.GetInputContext, a canceled CLI may leave
// one blocked reader until the process exits.
func readRelayPassword(ctx context.Context, input *os.File, output io.Writer) (password string, err error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	fd := int(input.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return "", errors.New("could not prepare terminal for hidden relay password input")
	}
	defer func() {
		if restoreErr := term.Restore(fd, state); restoreErr != nil {
			password = ""
			err = errors.New("could not restore terminal after relay password input")
		}
		fmt.Fprintln(output)
	}()
	if _, err := fmt.Fprint(output, "Relay access password (hidden): "); err != nil {
		return "", errors.New("could not display relay password prompt")
	}
	terminal := term.NewTerminal(struct {
		io.Reader
		io.Writer
	}{input, io.Discard}, "") // The hidden editor must never write input or race cancellation output.
	type result struct {
		password string
		err      error
	}
	done := make(chan result, 1)
	go func() {
		value, err := terminal.ReadPassword("")
		done <- result{value, err}
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case read := <-done:
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if read.err != nil {
			return "", errors.New("relay password input canceled or closed; rerun croc to try again")
		}
		return read.password, nil
	}
}
