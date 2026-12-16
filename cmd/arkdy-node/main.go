package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/p2p/protocol/circuitv2/relay"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	run(ctx)
	<-ctx.Done()
}

func run(ctx context.Context) {
	host, err := libp2p.New(
		libp2p.ListenAddrStrings(
			"/ip4/0.0.0.0/tcp/4001",
			"/ip4/0.0.0.0/udp/4001/quic-v1",
		),
		libp2p.ForceReachabilityPublic(),
		libp2p.EnableRelayService(
			relay.WithResources(relay.DefaultResources()),
		),
	)
	if err != nil {
		log.Fatalf("Failed to initialize relay host: %v", err)
	}
	defer host.Close()

	fmt.Println("Addresses:")
	for _, addr := range host.Addrs() {
		fmt.Printf("%s/p2p/%s\n", addr, host.ID().String())
	}

}
