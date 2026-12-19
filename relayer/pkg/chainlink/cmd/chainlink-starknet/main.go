package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/go-plugin"
	"github.com/pelletier/go-toml/v2"

	"github.com/smartcontractkit/chainlink-common/pkg/beholder"
	"github.com/smartcontractkit/chainlink-common/pkg/loop"
	"github.com/smartcontractkit/chainlink-common/pkg/types/core"

	pkgstarknet "github.com/smartcontractkit/chainlink-starknet/relayer/pkg/chainlink"
	starkchain "github.com/smartcontractkit/chainlink-starknet/relayer/pkg/chainlink/chain"
	stkcfg "github.com/smartcontractkit/chainlink-starknet/relayer/pkg/chainlink/config"
)

const (
	loggerName = "PluginStarknet"
)

func main() {
	s := loop.MustNewStartedServer(loggerName)
	defer s.Stop()

	p := &pluginRelayer{Plugin: loop.Plugin{Logger: s.Logger}}
	defer s.Logger.ErrorIfFn(p.Close, "Failed to close")

	s.MustRegister(p)

	stopCh := make(chan struct{})
	defer close(stopCh)

	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: loop.PluginRelayerHandshakeConfig(),
		Plugins: map[string]plugin.Plugin{
			loop.PluginRelayerName: &loop.GRPCPluginRelayer{
				PluginServer: p,
				BrokerConfig: loop.BrokerConfig{
					StopCh:   stopCh,
					Logger:   s.Logger,
					GRPCOpts: s.GRPCOpts,
				},
			},
		},
		GRPCServer: s.GRPCOpts.NewServer,
	})
}

type pluginRelayer struct {
	loop.Plugin
}

// NewRelayer implements the Loopp factory method used by the Loopp server to instantiate a starknet relayer
// [github.com/smartcontractkit/chainlink-common/pkg/loop.PluginRelayer]
// loopKs must be an implementation that can construct a starknet keystore adapter
// [github.com/smartcontractkit/chainlink-starknet/relayer/pkg/chainlink/txm.NewKeystoreAdapter]
func (c *pluginRelayer) NewRelayer(ctx context.Context, config string, loopKs, csaKS loop.Keystore, capRegistry core.CapabilitiesRegistry) (loop.Relayer, error) {
	d := toml.NewDecoder(strings.NewReader(config))
	d.DisallowUnknownFields()

	var cfg stkcfg.TOMLConfig
	if err := d.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("failed to decode config toml: %w", err)
	}
	cfg.SetDefaults()
	if err := cfg.ValidateConfig(); err != nil {
		return nil, fmt.Errorf("config is invalid: %w", err)
	}

	rawNodes := make([]map[string]string, 0, len(cfg.Nodes))
	for _, n := range cfg.Nodes {
		if n == nil || n.URL == nil {
			continue
		}
		rawNodes = append(rawNodes, map[string]string{"URL": n.URL.String()})
	}
	chainID := ""
	if cfg.ChainID != nil {
		chainID = *cfg.ChainID
	}
	// Do not log the serialized config: node URLs, API keys and the feeder URL are secrets.
	c.Logger.Infow("Creating relayer", "chainID", chainID, "nodes", len(cfg.Nodes))
	emitter := loop.NewPluginRelayerConfigEmitter(
		c.Logger,
		// The loop server owns the beholder client but does not expose it yet;
		// the plugin entrypoint has no caller to supply one.
		beholder.GetClient().Config.AuthPublicKeyHex, //nolint:staticcheck // SA1019: see above
		chainID,
		rawNodes,
	)
	startErr := emitter.Start(ctx)
	if startErr != nil {
		return nil, fmt.Errorf("failed to start plugin relayer config emitter: %w", startErr)
	}
	c.SubService(emitter)

	// Get beholder meter for injection into chain/txm. The loop server owns the
	// client but does not expose it yet; the plugin entrypoint has no caller to
	// supply one.
	meter := beholder.GetMeter() //nolint:staticcheck // SA1019: see above

	chain, err := starkchain.NewChain(&cfg, starkchain.ChainOpts{
		Logger:   c.Logger,
		KeyStore: loopKs,
		Meter:    meter,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create chain: %w", err)
	}
	r := pkgstarknet.NewRelayer(c.Logger, chain, capRegistry)

	c.SubService(r)

	return r, nil
}
