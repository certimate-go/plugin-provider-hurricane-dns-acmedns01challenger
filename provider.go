package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/certimate-go/certimate/pkg/core"
	upstream "github.com/go-acme/lego/v5/providers/dns/hurricane"
)

const (
	providerType = "hurricane-dns"
	accessType   = "hurricane-dns"
)

type accessConfig struct {
	Tokens setting `json:"tokens"`
}

func (c accessConfig) validate() error {
	if c.Tokens == "" {
		return fmt.Errorf("DNS access config requires %s", "tokens")
	}
	return nil
}

type providerConfig struct {
	dnsSettings
	HttpTimeout setting `json:"httpTimeout"`
}

func newChallenger(access accessConfig, opts providerConfig) (core.ACMEChallenger, error) {
	if err := access.validate(); err != nil {
		return nil, err
	}
	values := map[string]string{
		"HURRICANE_TOKENS":       string(access.Tokens),
		"HURRICANE_HTTP_TIMEOUT": string(opts.HttpTimeout),
	}
	restore, err := withEnvironment(values)
	if err != nil {
		return nil, err
	}
	defer restore()
	return upstream.NewDNSProvider()
}

func (*server) RuntimeConfig(context.Context) (json.RawMessage, error) {
	defaults := upstream.NewDefaultConfig()
	return json.Marshal(map[string]any{
		"propagation_timeout_seconds":          defaults.PropagationTimeout / time.Second,
		"propagation_polling_interval_seconds": defaults.PollingInterval / time.Second,
		"sequential":                           true,
		"sequence_interval_seconds":            defaults.SequenceInterval / time.Second,
	})
}
