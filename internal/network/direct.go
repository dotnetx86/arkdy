package network

import (
	"context"
	"fmt"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	lpnetwork "github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"
	"github.com/libp2p/go-msgio"
)

const (
	protocolID = protocol.ID("/arkdy/1.0.0")
)

func Send(ctx context.Context, h host.Host, target peer.ID, data []byte) error {
	streamCtx := network.WithAllowLimitedConn(ctx, "chat")
	stream, err := NewStream(streamCtx, h, target)
	if err != nil {
		return err
	}
	defer stream.Close()
	stop := context.AfterFunc(ctx, func() { _ = stream.Reset() })
	defer stop()

	err = msgio.NewVarintWriter(stream).WriteMsg(data)
	if err != nil {
		return fmt.Errorf("Error writing to a stream: %v", err)
	}

	return nil
}

func HandleIncoming(ctx context.Context, h host.Host, handle func(context.Context, peer.ID, []byte) error) {
	h.SetStreamHandler(protocolID, func(stream lpnetwork.Stream) {
		defer stream.Close()
		requestCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		stop := context.AfterFunc(requestCtx, func() { _ = stream.Reset() })
		defer stop()

		reader := msgio.NewVarintReaderSize(stream, 1024)
		msg, err := reader.ReadMsg()
		defer reader.ReleaseMsg(msg)
		if err != nil {
			_ = stream.Reset()
			return
		}

		err = handle(requestCtx, stream.Conn().RemotePeer(), msg)
		if err != nil {
			_ = stream.Reset()
			return
		}

	})
}

func NewStream(ctx context.Context, h host.Host, target peer.ID) (network.Stream, error) {
	// peerAddr, err := peer.AddrInfoFromString(multiaddr)
	// if err != nil {
	// 	return nil, fmt.Errorf("Error building AddrInfo: %v", err)
	// }

	stream, err := h.NewStream(ctx, target, protocolID)

	if err != nil {
		return nil, fmt.Errorf("Error opening a stream: %v", err)
	}

	// rw := bufio.NewReadWriter(bufio.NewReader(stream), bufio.NewWriter(stream))

	return stream, nil
}
