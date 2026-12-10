package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	framework "github.com/schollz/croc/v11/internal/cli"
	"github.com/schollz/croc/v11/src/croc"
	"github.com/schollz/croc/v11/src/models"
)

func isolateDefaultCLI(t *testing.T) {
	t.Helper()
	t.Setenv("CROC_CONFIG_DIR", t.TempDir())
	for _, key := range []string{"CROC_MULTIRELAY_CONFIG", "CROC_REMOTE_RELAY_PASS", "CROC_RELAY", "CROC_RELAY6", "CROC_STORE_TOKEN", "CROC_SECRET", "CROC_PASS"} {
		t.Setenv(key, "")
	}
}

func TestMultiRelayDefaultSelection(t *testing.T) {
	isolateDefaultCLI(t)
	custom := filepath.Join(t.TempDir(), "custom.yaml")
	data, err := os.ReadFile("../../examples/multirelay/relays.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(custom, data, 0600); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name           string
		args           []string
		env, installed bool
		multi, builtin bool
		wantErr        bool
	}{
		{name: "receive", args: []string{"croc"}, multi: true, builtin: true},
		{name: "send", args: []string{"croc", "send"}, multi: true, builtin: true},
		{name: "custom flag", args: []string{"croc", "--multirelay-config", custom, "send"}, multi: true},
		{name: "custom env", args: []string{"croc"}, env: true, multi: true},
		{name: "installed", args: []string{"croc"}, installed: true, multi: true},
		{name: "legacy", args: []string{"croc", "--single-relay"}},
		{name: "legacy installed", args: []string{"croc", "--single-relay"}, installed: true},
		{name: "legacy conflict", args: []string{"croc", "--single-relay", "--multirelay-config", custom}, wantErr: true},
		{name: "relay", args: []string{"croc", "--relay", "127.0.0.1:1", "send"}},
		{name: "ipv6", args: []string{"croc", "--relay6", "[::1]:1"}},
		{name: "local", args: []string{"croc", "--local"}},
		{name: "ip", args: []string{"croc", "--ip", "127.0.0.1:1"}},
		{name: "no-multi", args: []string{"croc", "send", "--no-multi"}},
		{name: "qr", args: []string{"croc", "send", "--qrcode"}},
		{name: "derp", args: []string{"croc", "send", "--transport", "derp"}},
		{name: "missing custom", args: []string{"croc", "--multirelay-config", custom + "-missing"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("CROC_MULTIRELAY_CONFIG", "")
			if test.env {
				t.Setenv("CROC_MULTIRELAY_CONFIG", custom)
			}
			dir := t.TempDir()
			t.Setenv("CROC_CONFIG_DIR", dir)
			if test.installed {
				if err := os.WriteFile(filepath.Join(dir, "multirelay.yaml"), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			calls := 0
			action := func(c *framework.Context) error {
				mode := croc.TransportAuto
				if c.String("transport") != "" {
					mode, _ = croc.ParseTransportMode(c.String("transport"))
				}
				options := croc.Options{IsSender: c.Command != nil && c.Command.Name == "send", Transport: mode, OnlyLocal: c.Bool("local"), IP: c.String("ip"), NoMultiplexing: c.Bool("no-multi"), ShowQrCode: c.Bool("qrcode"), RelayPassword: "old-remembered-credential"}
				enabled, err := configureMultiRelayWithPrompt(c, &options, func(context.Context) (string, error) { calls++; return "prompt-test-credential", nil })
				if (err != nil) != test.wantErr {
					t.Fatalf("selection error = %v", err)
				}
				if enabled != test.multi || (options.MultiRelayPool != nil) != test.builtin {
					t.Fatal("incorrect mode")
				}
				if err != nil {
					return nil
				}
				if test.builtin {
					if options.MultiRelayConfig != "" || options.RelayAddress != "34.1.199.227:19009" || options.RelayAddress6 != "" || options.PublicRelay || !options.DisableLocal || options.RelayPassword != models.DEFAULT_PASSPHRASE {
						t.Fatal("built-in mode did not suppress legacy discovery")
					}
					if len(options.MultiRelayPool.Pairs) != 2 || options.MultiRelayPool.Pairs[0].ID != "primary" || options.MultiRelayPool.Pairs[1].ID != "backup" {
						t.Fatal("incorrect built-in pair order")
					}
					for _, pair := range options.MultiRelayPool.Pairs {
						for _, relay := range pair.Relays {
							value, err := relay.Password("")
							if err != nil || value != "prompt-test-credential" {
								t.Fatal("not shared")
							}
						}
					}
					serialized, err := json.Marshal(options)
					if err != nil || strings.Contains(string(serialized), "prompt-test-credential") {
						t.Fatal("credential remembered")
					}
				}
				if !test.multi && c.Bool("single-relay") && !options.DisableMultiRelay {
					t.Fatal("legacy mode can reactivate installed config")
				}
				return nil
			}
			app := newApp()
			app.Action = action
			for _, command := range app.Commands {
				if command.Name == "send" {
					command.Action = action
				}
			}
			if err := app.Run(test.args); err != nil {
				t.Fatal(err)
			}
			if (calls == 1) != test.builtin {
				t.Fatal("unexpected password prompt count", calls)
			}
		})
	}
}

func TestMultiRelayDefaultPasswordResolution(t *testing.T) {
	for _, test := range []struct {
		name, env, entered string
		promptErr          error
		wantErr            bool
		calls              int
	}{
		{name: "environment", env: "env-credential"},
		{name: "prompt", entered: "entered-credential", calls: 1},
		{name: "empty", calls: 1, wantErr: true},
		{name: "cancel", promptErr: context.Canceled, calls: 1, wantErr: true},
		{name: "input error", promptErr: io.ErrUnexpectedEOF, calls: 1, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			got, err := resolveRelayPassword(context.Background(), func(key string) string {
				if key != remoteRelayPasswordEnv {
					t.Fatal(key)
				}
				return test.env
			}, func(context.Context) (string, error) { calls++; return test.entered, test.promptErr })
			if (err != nil) != test.wantErr || calls != test.calls {
				t.Fatal("incorrect resolution", err, calls)
			}
			if !test.wantErr {
				want := test.env
				if want == "" {
					want = test.entered
				}
				if got != want {
					t.Fatal("wrong credential")
				}
			}
			if test.promptErr != nil && !errors.Is(err, test.promptErr) {
				t.Fatal("input error lost")
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := resolveRelayPassword(ctx, func(string) string { return "env" }, func(context.Context) (string, error) { t.Fatal("prompt after cancel"); return "", nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestMultiRelayDefaultNonInteractive(t *testing.T) {
	isolateDefaultCLI(t)
	input, err := os.CreateTemp(t.TempDir(), "input")
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	old := os.Stdin
	os.Stdin = input
	defer func() { os.Stdin = old }()
	file := filepath.Join(t.TempDir(), "payload.bin")
	if err := os.WriteFile(file, make([]byte, 65537), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"croc"}, {"croc", "--ignore-stdin", "send", file}} {
		err := newApp().Run(args)
		if err == nil || !strings.Contains(err.Error(), "CROC_REMOTE_RELAY_PASS") || !strings.Contains(err.Error(), "interactive terminal") {
			t.Fatalf("missing actionable error: %v", err)
		}
	}
}

func TestMultiRelayUnrelatedCommandsDoNotPrompt(t *testing.T) {
	isolateDefaultCLI(t)
	t.Setenv("CROC_MULTIRELAY_CONFIG", filepath.Join(t.TempDir(), "does-not-exist"))
	for _, args := range [][]string{{"croc", "--help"}, {"croc", "--version"}, {"croc", "send", "--help"}, {"croc", "relay", "--help"}, {"croc", "update", "--help"}, {"croc", "generate-fish-completion"}, {"croc", "relay", "--max-rooms-open", "0"}, {"croc", "update"}, {"croc", "upgrade"}} {
		app := newApp()
		var output bytes.Buffer
		app.Writer = &output
		app.ErrWriter = &output
		err := app.Run(args)
		if err != nil && (strings.Contains(err.Error(), "password") || strings.Contains(err.Error(), "multirelay config")) {
			t.Fatalf("unrelated operation activated client: %v", err)
		}
		if strings.Contains(output.String(), "Relay access password") {
			t.Fatal("unexpected prompt")
		}
		if args[len(args)-1] == "update" || args[len(args)-1] == "upgrade" {
			if err == nil || !strings.Contains(err.Error(), "installation is disabled") {
				t.Fatal("upstream updater allowed")
			}
		}
	}
}

func TestMultiRelayCustomFlagBeatsEnvironmentAndRememberOmitsPassword(t *testing.T) {
	isolateDefaultCLI(t)
	custom := filepath.Join(t.TempDir(), "custom.yaml")
	data, err := os.ReadFile("../../examples/multirelay/relays.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(custom, data, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CROC_MULTIRELAY_CONFIG", custom+"-missing")
	app := newApp()
	app.Action = func(c *framework.Context) error {
		options := croc.Options{Transport: croc.TransportAuto}
		enabled, err := configureMultiRelayWithPrompt(c, &options, func(context.Context) (string, error) {
			t.Fatal("custom configuration requested built-in password")
			return "", nil
		})
		if err != nil || !enabled || options.MultiRelayConfig != custom || options.MultiRelayPool != nil {
			t.Fatal("flag did not override environment", err)
		}
		return nil
	}
	if err := app.Run([]string{"croc", "--multirelay-config", custom}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CROC_MULTIRELAY_CONFIG", "")
	app = newApp()
	for _, command := range app.Commands {
		if command.Name == "send" {
			command.Action = func(c *framework.Context) error {
				options := croc.Options{Transport: croc.TransportAuto, RelayPassword: "previously-remembered-private-password"}
				enabled, err := configureMultiRelayWithPrompt(c, &options, func(context.Context) (string, error) { return "new-private-runtime-password", nil })
				if err != nil || !enabled {
					t.Fatal(err)
				}
				saveConfig(c, options)
				data, err := os.ReadFile(getSendConfigFile(false))
				if err != nil {
					t.Fatal(err)
				}
				if bytes.Contains(data, []byte("private-")) || bytes.Contains(data, []byte("MultiRelayPool")) {
					t.Fatal("private credential persisted")
				}
				return nil
			}
		}
	}
	if err := app.Run([]string{"croc", "--remember", "send"}); err != nil {
		t.Fatal(err)
	}
}
