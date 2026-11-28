package multirelay

import (
	_ "embed"
	"errors"
	"strings"
)

//go:embed defaults.yaml
var defaultYAML string

// Builtin parses and validates the public defaults through the custom-config
// loader. No credentials are included in the embedded resource.
func Builtin() (*Config, error) {
	config, err := Parse(strings.NewReader(defaultYAML))
	if err != nil {
		return nil, err
	}
	return &config, nil
}

// runtimePassword never serializes with a Relay and redacts formatted output.
type runtimePassword struct{ value string }

func (runtimePassword) String() string   { return "[redacted]" }
func (runtimePassword) GoString() string { return "[redacted]" }

// WithSharedPassword returns a private copy with an in-memory credential for
// both lanes. Public configuration and its fingerprint remain unchanged.
// Custom configurations continue to use their individual password_env values.
func (config Config) WithSharedPassword(password string) (*Config, error) {
	if password == "" {
		return nil, errors.New("relay password must not be empty")
	}
	result := Config{Version: config.Version, Pairs: make([]Pair, len(config.Pairs))}
	for i, pair := range config.Pairs {
		result.Pairs[i] = Pair{ID: pair.ID, Relays: append([]Relay(nil), pair.Relays...)}
		for j := range pair.Relays {
			result.Pairs[i].Relays[j].password = &runtimePassword{value: password}
		}
	}
	return &result, nil
}
