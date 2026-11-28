package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/schollz/croc/v11/internal/cli"
	"github.com/schollz/croc/v11/src/croc"
	"github.com/schollz/croc/v11/src/models"
	"github.com/schollz/croc/v11/src/multirelay"
)

// Select the configured pool before CLI public-relay discovery. New validates
// it again and owns the authenticated configuration used for the transfer.
func configureMultiRelay(c *cli.Context, options *croc.Options) (bool, error) {
	return configureMultiRelayWithPrompt(c, options, promptRelayPassword)
}

func configureMultiRelayWithPrompt(c *cli.Context, options *croc.Options, prompt func(context.Context) (string, error)) (bool, error) {
	selected := c.String("multirelay-config")
	if c.Bool("single-relay") {
		if selected != "" || os.Getenv("CROC_MULTIRELAY_CONFIG") != "" {
			return false, errors.New("--single-relay cannot be combined with an explicit multirelay configuration")
		}
		options.DisableMultiRelay = true
		return false, nil
	}
	config, err := multirelay.LoadSelected(selected)
	if err != nil {
		return false, err
	}
	if config == nil {
		// Existing explicit routing/mode options retain their legacy meaning.
		// --relay alone must still select an intentional single-relay operation.
		if (c.IsSet("relay") && c.String("relay") != "") || (c.IsSet("relay6") && c.String("relay6") != "") || options.OnlyLocal || options.IP != "" || options.NoMultiplexing || options.ShowQrCode || options.Transport == croc.TransportDERP ||
			(options.RelayAddress != "" && options.RelayAddress != models.DEFAULT_RELAY) ||
			(options.RelayAddress6 != "" && options.RelayAddress6 != models.DEFAULT_RELAY6) {
			return false, nil
		}
		config, err = multirelay.Builtin()
		if err != nil {
			return false, fmt.Errorf("built-in multirelay configuration: %w", err)
		}
		password, err := resolveRelayPassword(c.Context, os.Getenv, prompt)
		if err != nil {
			return false, err
		}
		config, err = config.WithSharedPassword(password)
		if err != nil {
			return false, err
		}
		options.MultiRelayPool = config
		// The credential lives only in the pool, never in remembered options or
		// the legacy receiver command printed by upstream Croc.
		options.RelayPassword = models.DEFAULT_PASSPHRASE
	}
	if options.Transport == croc.TransportDERP {
		return false, errors.New("multirelay cannot use --transport derp")
	}
	if selected == "" {
		selected = os.Getenv("CROC_MULTIRELAY_CONFIG")
	}
	if selected == "" && options.MultiRelayPool == nil {
		selected, err = multirelay.DefaultPath()
		if err != nil {
			return false, err
		}
	}
	if selected != "" {
		selected, err = filepath.Abs(selected)
		if err != nil {
			return false, err
		}
	}
	options.MultiRelayConfig = selected
	options.RelayAddress = config.Pairs[0].Relays[0].ControlAddress()
	options.RelayAddress6 = ""
	options.DisableLocal = true
	options.PublicRelay = false
	return true, nil
}
func rejectMultiRelayStore(c *cli.Context) error {
	config, err := multirelay.LoadSelected(c.String("multirelay-config"))
	if err != nil {
		return err
	}
	if config != nil {
		return errors.New("stored transfers cannot use the configured two-relay protocol")
	}
	return nil
}
