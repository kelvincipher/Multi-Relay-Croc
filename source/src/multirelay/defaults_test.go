package multirelay

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestBuiltinConfigurationAndCredentials(t *testing.T) {
	config, err := Builtin()
	if err != nil {
		t.Fatal(err)
	}
	if config.Version != 1 || len(config.Pairs) != 1 || config.Pairs[0].ID != "primary" {
		t.Fatal("unexpected built-in pool")
	}
	for lane, want := range []struct{ id, address string }{{"relay-a", "34.1.199.227"}, {"relay-b", "35.213.116.148"}} {
		relay := config.Pairs[0].Relays[lane]
		if relay.ID != want.id || relay.Address != want.address || relay.ControlPort != 19009 || relay.DataPort != 19010 || relay.PasswordEnv != "CROC_REMOTE_RELAY_PASS" {
			t.Fatal("incorrect relay order or schema", lane)
		}
	}
	before, err := config.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	secret := "unit-test-only-private-credential"
	bound, err := config.WithSharedPassword(secret)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CROC_REMOTE_RELAY_PASS", "different-environment-credential")
	resolved, err := bound.Resolve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	after, err := resolved.Fingerprint()
	if err != nil || before != after {
		t.Fatal("credential changed strict matching", err)
	}
	for _, relay := range resolved.Pairs[0].Relays {
		got, err := relay.Password("insecure-fallback")
		if err != nil || got != secret {
			t.Fatal("runtime credential was not preserved by Resolve")
		}
	}
	original, err := config.Pairs[0].Relays[0].Password("")
	if err != nil || original != "different-environment-credential" {
		t.Fatal("original configuration mutated")
	}
	data, err := json.Marshal(bound)
	if err != nil {
		t.Fatal(err)
	}
	for _, output := range []string{string(data), fmt.Sprintf("%v", bound), fmt.Sprintf("%+v", bound), fmt.Sprintf("%#v", bound), fmt.Sprintf("%+v", bound.Pairs[0].Relays[0])} {
		if strings.Contains(output, secret) {
			t.Fatal("runtime credential exposed")
		}
	}
	if _, err := config.WithSharedPassword(""); err == nil {
		t.Fatal("empty runtime password accepted")
	}
}

func TestBuiltinInvalidFailsClosed(t *testing.T) {
	original := defaultYAML
	defer func() { defaultYAML = original }()
	for _, bad := range []string{"version: 99\npairs: []", "not: valid", ""} {
		defaultYAML = bad
		if config, err := Builtin(); err == nil || config != nil {
			t.Fatal("invalid embedded resource accepted")
		}
	}
}
