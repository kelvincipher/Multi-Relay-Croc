package cli

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/creack/pty"
	"golang.org/x/term"
)

type relayPromptOutput struct {
	bytes.Buffer
	once  sync.Once
	ready chan struct{}
}

func (w *relayPromptOutput) Write(data []byte) (int, error) {
	n, err := w.Buffer.Write(data)
	if bytes.Contains(data, []byte("Relay access password")) {
		w.once.Do(func() { close(w.ready) })
	}
	return n, err
}

func TestRelayPasswordTerminal(t *testing.T) {
	for _, scenario := range []string{"password", "empty", "cancel key", "EOF", "context cancellation", "input error"} {
		t.Run(scenario, func(t *testing.T) {
			master, slave, err := pty.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer master.Close()
			defer slave.Close()
			before, err := term.GetState(int(slave.Fd()))
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			output := &relayPromptOutput{ready: make(chan struct{})}
			type result struct {
				value string
				err   error
			}
			done := make(chan result, 1)
			go func() { value, err := readRelayPassword(ctx, slave, output); done <- result{value, err} }()
			select {
			case <-output.ready:
			case <-time.After(2 * time.Second):
				t.Fatal("no prompt")
			}
			raw, err := term.GetState(int(slave.Fd()))
			if err != nil || reflect.DeepEqual(raw, before) {
				t.Fatal("hidden terminal mode not enabled")
			}
			switch scenario {
			case "password":
				_, err = master.Write([]byte("private-fixture-passworX\x7fd\r"))
			case "empty":
				_, err = master.Write([]byte("\r"))
			case "cancel key":
				_, err = master.Write([]byte{3})
			case "EOF":
				_, err = master.Write([]byte{4})
			case "context cancellation":
				cancel()
			case "input error":
				err = master.Close()
			}
			if err != nil {
				t.Fatal(err)
			}
			select {
			case got := <-done:
				if scenario == "password" {
					if got.err != nil || got.value != "private-fixture-password" {
						t.Fatal("password read failed", got.err)
					}
				} else if scenario == "empty" {
					if got.err != nil || got.value != "" {
						t.Fatal("empty input")
					}
				} else if got.err == nil {
					t.Fatal("input failure accepted")
				}
				if scenario == "context cancellation" && !errors.Is(got.err, context.Canceled) {
					t.Fatal(got.err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("password input did not finish")
			}
			if strings.Contains(output.String(), "private-fixture") {
				t.Fatal("password echoed")
			}
			if scenario != "input error" {
				after, err := term.GetState(int(slave.Fd()))
				if err != nil || !reflect.DeepEqual(after, before) {
					t.Fatal("terminal state not restored", err)
				}
			}
		})
	}
}
