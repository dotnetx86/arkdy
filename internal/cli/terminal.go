package cli

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"

	core "github.com/dotnetx86/arkdy/internal/client"
	"github.com/dotnetx86/arkdy/internal/network"
)

func Run(ctx context.Context) {
	// dest := flag.String("d", "", "Destination address")
	port := flag.Int("p", 9000, "Port number")
	help := flag.Bool("help", false, "Display the help message")
	debug := flag.Bool("debug", false, "Show debug information")

	flag.Parse()

	if *help {
		fmt.Printf("This program demonstrates a simple p2p chat application using libp2p\n\n")
		fmt.Println("Usage: Run './arkdy -d <MULTIADDR>' where <MULTIADDR> is multiaddress of previous listener host.")

		os.Exit(0)
	}

	level := slog.LevelInfo
	if *debug {
		level = slog.LevelDebug
	}

	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: level,
	})
	slog.SetDefault(slog.New(handler))

	client, err := core.NewClient(ctx, network.HostConfig{Port: *port})
	if err != nil {
		log.Fatalf("Error initializing the client: %v", err)
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-client.Messages():
			fmt.Printf("[%s] %s\n", msg.From, msg.Text)
		}
	}

}

// func PutData(rw *bufio.ReadWriter) error {
// 	for {
// 		str, err := messaging.Read(rw)
// 		// str, _ := rw.ReadString('\n')

// 		if err != nil {
// 			log.Fatal(err)
// 		}
// 		if str != "\n" {
// 			// Green console colour: 	\x1b[32m
// 			// Reset console colour: 	\x1b[0m
// 			fmt.Printf("%s", str)
// 		}

// 	}
// }

// func GetData(rw *bufio.ReadWriter) error {
// 	stdReader := bufio.NewReader(os.Stdin)

// 	for {
// 		fmt.Print("> ")
// 		sendData, err := stdReader.ReadString('\n')
// 		if err != nil {
// 			log.Fatal(err)
// 		}

// 		err = messaging.Write(rw, sendData)
// 		if err != nil {
// 			log.Fatal(err)
// 		}

// 		// rw.WriteString(fmt.Sprintf("%s\n", sendData))
// 		// rw.Flush()
// 	}
// }
