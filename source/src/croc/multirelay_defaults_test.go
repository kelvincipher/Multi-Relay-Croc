package croc

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/multirelay"
)

func TestMultiRelayInMemoryConfiguration(t *testing.T) {
	for _, wrong := range []bool{false, true} {
		name := "authenticated transfer"
		if wrong {
			name = "incorrect password fails closed"
		}
		t.Run(name, func(t *testing.T) {
			t.Setenv("CROC_REMOTE_RELAY_PASS", "environment-must-not-replace-runtime-password")
			a, b := mrStartRelay(t, "relay-a"), mrStartRelay(t, "relay-b")
			config, err := multirelay.Builtin()
			if err != nil {
				t.Fatal(err)
			}
			for lane, relay := range []*mrTestRelay{a, b} {
				config.Pairs[0].Relays[lane].Address = relay.config.Address
				config.Pairs[0].Relays[lane].ControlPort = relay.config.ControlPort
				config.Pairs[0].Relays[lane].DataPort = relay.config.DataPort
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			makeClient := func(sender bool) *Client {
				credential := "multirelay-test"
				if wrong && sender {
					credential = "incorrect-runtime-password"
				}
				bound, err := config.WithSharedPassword(credential)
				if err != nil {
					t.Fatal(err)
				}
				client, err := NewCtx(ctx, Options{IsSender: sender, SharedSecret: "5-multirelay-test-secret", Curve: "p256", RelayPassword: "multirelay-test", MultiRelayPool: bound, OutDir: t.TempDir(), NoPrompt: true, NoCompress: true, DisableClipboard: true})
				if err != nil {
					t.Fatal(err)
				}
				client.multi.setupTimeout = 500 * time.Millisecond
				client.multi.idleTimeout = time.Second
				data, err := json.Marshal(client.Options)
				if err != nil || strings.Contains(string(data), credential) && credential != "multirelay-test" {
					t.Fatal("runtime credential serialized")
				}
				return client
			}
			sender, receiver := makeClient(true), makeClient(false)
			_, sendErr, receiveErr := mrRun(t, sender, receiver, int(2*multiRelayChunk+7))
			if wrong {
				if sendErr == nil || receiveErr == nil || !errors.Is(sendErr, multirelay.ErrExhausted) {
					t.Fatal("incorrect password did not fail closed", sendErr, receiveErr)
				}
				if strings.Contains(sendErr.Error(), "incorrect-runtime-password") {
					t.Fatal("credential exposed in error")
				}
			} else if sendErr != nil || receiveErr != nil {
				t.Fatal(sendErr, receiveErr)
			}
			if sender.multi == nil || receiver.multi == nil || sender.Options.PublicRelay || receiver.Options.PublicRelay {
				t.Fatal("legacy fallback activated")
			}
		})
	}
}

func TestMultiRelayInMemoryInvalidAndPrecedence(t *testing.T) {
	options := Options{IsSender: true, SharedSecret: "5-multirelay-test-secret", Curve: "p256", MultiRelayPool: &multirelay.Config{Version: 99}}
	if client, err := New(options); err == nil || client != nil {
		t.Fatal("invalid pool silently fell back")
	}
	config, _ := multirelay.Builtin()
	options.MultiRelayConfig = mrConfigPath(t, *config)
	client, err := New(options)
	if err != nil || client.multi == nil {
		t.Fatal("explicit config did not override invalid memory pool", err)
	}
	options.MultiRelayConfig = ""
	options.MultiRelayPool = config
	t.Setenv("CROC_MULTIRELAY_CONFIG", mrConfigPath(t, multirelay.Config{Version: 99}))
	options.DisableMultiRelay = true
	client, err = New(options)
	if err != nil || client.multi != nil {
		t.Fatal("explicit legacy mode loaded multirelay", err)
	}
}

func TestMultiRelayInMemoryUnreachableFailsClosed(t *testing.T) {
	config, err := multirelay.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	var listeners []net.Listener
	for i := 0; i < 4; i++ {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		listeners = append(listeners, listener)
	}
	for lane := range config.Pairs[0].Relays {
		relay := &config.Pairs[0].Relays[lane]
		relay.Address = "127.0.0.1"
		relay.ControlPort = listeners[2*lane].Addr().(*net.TCPAddr).Port
		relay.DataPort = listeners[2*lane+1].Addr().(*net.TCPAddr).Port
	}
	for _, listener := range listeners {
		listener.Close()
	}
	bound, err := config.WithSharedPassword("local-unreachable-test-password")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	client, err := NewCtx(ctx, Options{IsSender: true, SharedSecret: "5-multirelay-test-secret", Curve: "p256", MultiRelayPool: bound, DisableClipboard: true})
	if err != nil {
		t.Fatal(err)
	}
	client.multi.setupTimeout = time.Second
	err = client.multiRelayTransfer()
	if !errors.Is(err, multirelay.ErrExhausted) || client.multi == nil || client.Options.PublicRelay || !client.Options.DisableLocal {
		t.Fatal("unreachable pool did not fail closed", err)
	}
}
