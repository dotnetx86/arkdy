package network

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/dotnetx86/arkdy/internal/identity"
	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/p2p/security/noise"
	ma "github.com/multiformats/go-multiaddr"
)

type HostConfig struct {
	Port int
}

func NewHost(ctx context.Context, cfg HostConfig) (host.Host, error) {
	listenAddrs := []string{
		"/ip4/0.0.0.0/tcp/0",
		"/ip4/0.0.0.0/udp/0/quic-v1",
	}

	addrs := make([]ma.Multiaddr, 0, len(listenAddrs))
	for _, addr := range listenAddrs {
		parsed, err := ma.NewMultiaddr(addr)
		if err != nil {
			return nil, fmt.Errorf("Error parsing multiaddress: %v", err)
		}
		addrs = append(addrs, parsed)
	}

	priv, err := identity.CreateIdentity()
	if err != nil {
		return nil, err
	}

	h, err := libp2p.New(
		libp2p.Identity(priv),
		libp2p.ListenAddrs(addrs...),
		libp2p.Security(noise.ID, noise.New),
	)
	if err != nil {
		return nil, fmt.Errorf("Error creating a host: %v", err)
	}

	slog.Debug("Successfully created a host", "priv", priv, "addrs", addrs)
	return h, nil
}
