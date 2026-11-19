package client

import (
	"bufio"
	"context"
	"log"
	"log/slog"

	"github.com/dotnetx86/arkdy/internal/messaging"
	"github.com/dotnetx86/arkdy/internal/network"
	lpnetwork "github.com/libp2p/go-libp2p/core/network"
)

func Run(ctx context.Context, dest string, port int, PutData func(*bufio.ReadWriter) error, GetData func(*bufio.ReadWriter) error) {
	h, err := messaging.Init(ctx, port)
	h.SetStreamHandler("/arkdy/1.0.0", func(s lpnetwork.Stream) {
		rw := bufio.NewReadWriter(bufio.NewReader(s), bufio.NewWriter(s))

		go PutData(rw)
		go GetData(rw)

		slog.Debug("Set the stream handler")
	})

	if err != nil {
		log.Fatal(err)
	}

	if dest != "" {
		err := network.Connect(h, dest)
		if err != nil {
			log.Fatal(err)
		}

		s, err := network.NewStream(ctx, h, dest)
		if err != nil {
			log.Fatal(err)
		}

		rw := bufio.NewReadWriter(bufio.NewReader(s), bufio.NewWriter(s))

		go PutData(rw)
		go GetData(rw)

	}

}
