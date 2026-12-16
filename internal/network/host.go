package network

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/dotnetx86/arkdy/internal/identity"
	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/host/autorelay"
	ma "github.com/multiformats/go-multiaddr"
)

type HostConfig struct {
	Relays []peer.AddrInfo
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

	fmt.Println(cfg.Relays)

	h, err := libp2p.New(
		libp2p.Identity(priv),
		libp2p.ListenAddrs(addrs...),
		// libp2p.Security(noise.ID, noise.New),
		libp2p.ForceReachabilityPrivate(),
		libp2p.EnableAutoRelayWithStaticRelays(
			cfg.Relays,
			autorelay.WithNumRelays(1),
			autorelay.WithMinCandidates(1),
			autorelay.WithBootDelay(5*time.Second),
		),
		libp2p.EnableHolePunching(),
	)
	if err != nil {
		return nil, fmt.Errorf("Error creating a host: %v", err)
	}
	slog.Debug("Successfully created a host", "addrs", addrs)

	// err = h.Connect(ctx, cfg.Relays[0])
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// sub, err := h.EventBus().Subscribe(new(event.EvtLocalAddressesUpdated))
	// if err != nil {
	// 	panic(err)
	// }
	// defer sub.Close()

	// go func() {
	// 	for e := range sub.Out() {
	// 		evt := e.(event.EvtLocalAddressesUpdated)
	// 		for _, addr := range evt.Current {
	// 			fmt.Printf("[AutoRelay] Active Address: %s/p2p/%s\n", addr.Address, h.ID())
	// 		}
	// 	}
	// }()

	return h, nil
}
