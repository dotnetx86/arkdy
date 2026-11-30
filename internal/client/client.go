package client

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/dotnetx86/arkdy/internal/network"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
)

type Message struct {
	From peer.ID
	Text string
}

type Client struct {
	host     host.Host
	ctx      context.Context
	cancel   context.CancelFunc
	messages chan Message
}

func NewClient(ctx context.Context, cfg network.HostConfig) (*Client, error) {
	h, err := network.NewHost(ctx, cfg)
	if err != nil {
		return nil, err
	}

	clientCtx, cancel := context.WithCancel(ctx)
	c := &Client{host: h, ctx: clientCtx, cancel: cancel, messages: make(chan Message, 64)}

	network.HandleIncoming(clientCtx, h, func(ctx context.Context, peerID peer.ID, data []byte) error {
		select {
		case c.messages <- Message{From: peerID, Text: string(data)}:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	return c, nil
}

func (c *Client) Messages() <-chan Message { return c.messages }

func (c *Client) Connect(ctx context.Context, multiaddr string) error {
	addrInfo, err := peer.AddrInfoFromString(multiaddr)
	if err != nil {
		return fmt.Errorf("Error building AddrInfo: %v", err)
	}

	connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	stop := context.AfterFunc(c.ctx, cancel)
	defer stop()

	err = c.host.Connect(connectCtx, *addrInfo)
	if err != nil {
		return fmt.Errorf("Error connecting to a peer: %v", err)
	}

	slog.Debug("Successfully connected to the peer", "multiaddr", multiaddr)
	return nil
}

func (c *Client) Disconnect() error {
	c.cancel()
	return nil
}

func (c *Client) Send(ctx context.Context, target peer.ID, text string) error {
	sendCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return network.Send(sendCtx, c.host, target, []byte(text))
}

// func Run(ctx context.Context, dest string, port int, PutData func(*bufio.ReadWriter) error, GetData func(*bufio.ReadWriter) error) {
// 	h, err := messaging.Init(ctx, port)
// 	h.SetStreamHandler("/arkdy/1.0.0", func(s lpnetwork.Stream) {
// 		rw := bufio.NewReadWriter(bufio.NewReader(s), bufio.NewWriter(s))

// 		go PutData(rw)
// 		go GetData(rw)

// 		slog.Debug("Set the stream handler")
// 	})

// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	if dest != "" {
// 		err := network.Connect(h, dest)
// 		if err != nil {
// 			log.Fatal(err)
// 		}

// 		s, err := network.NewStream(ctx, h, dest)
// 		if err != nil {
// 			log.Fatal(err)
// 		}

// 		rw := bufio.NewReadWriter(bufio.NewReader(s), bufio.NewWriter(s))

// 		go PutData(rw)
// 		go GetData(rw)

// 	}

// }
