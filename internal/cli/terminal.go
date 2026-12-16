package cli

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"slices"
	"strconv"
	"strings"

	core "github.com/dotnetx86/arkdy/internal/client"
	"github.com/dotnetx86/arkdy/internal/network"
	db_funcs "github.com/dotnetx86/arkdy/internal/db"
    "database/sql"
	uuid "github.com/google/uuid"
	"github.com/libp2p/go-libp2p/core/peer"
)

func Run(ctx context.Context) {
	dbPath := "localdb_msgs.db"
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		db_funcs.CreateMsgsDB()
	} else if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}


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

	lines := make(chan string)
	errCh := make(chan error, 1)

	go func() {
		defer close(lines)
		defer close(errCh)

		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			select {
			case <-ctx.Done():
				return
			case lines <- scanner.Text():
			}
		}

		if err := scanner.Err(); err != nil {
			errCh <- err
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return

		case msg := <-client.Messages():
			fmt.Printf("[%s] %s\n", msg.From, msg.Text)
			seq, err := db_funcs.GetNextSeq(db, msg.From.String())
			if err != nil {
				log.Printf("Error getting next message sequence: %v", err)
				continue
			}
			msg_tw := db_funcs.Message{
				MsgID: NewID(),
				ChatID: msg.From.String(),
				Sealed: []byte(msg.Text),
				Seq: seq,
				Direction: "incoming",
				Status: "received",
			}
			if err := db_funcs.AddMessage(db, msg_tw); err != nil {
				log.Printf("Error saving message: %v", err)
			}



		case line, ok := <-lines:
			if !ok {
				log.Fatalf("Error reading from stdin: %v", <-errCh)
			}

			fmt.Printf("New line from input: %s\n", line)
			line = strings.TrimSpace(line)
			args := parseArgs(line)
			if args == nil {
				if client.Selected != "" && line != "" {
					client.Send(ctx, client.Selected, line)
					seq, err := db_funcs.GetNextSeq(db, client.Selected.String())
					if err != nil {
						log.Printf("Error getting next message sequence: %v", err)
						continue
					}
					msg_tw := db_funcs.Message{
						MsgID: NewID(),
						ChatID: client.Selected.String(),
						Sealed: []byte(line),
						Seq: seq,
						Direction: "outcoming",
						Status: "received",
					}
					if err := db_funcs.AddMessage(db, msg_tw); err != nil {
						log.Printf("Error saving message: %v", err)
					}

				}

				continue
			}

			switch args[0] {
			case "/quit":
				return

			case "/help":
				printHelp()

			case "/addr":
				fmt.Println("Peer addresses:")
				addrs := client.Addresses()
				for _, addr := range addrs {
					fmt.Println(addr)
				}

			case "/chats":
				fmt.Println("Connected peers:")
				for i, chat := range client.Connected {
					fmt.Printf("[%d] %s\n", i, chat)
				}

			case "/chat":
				if len(args) < 2 {
					continue
				}

				idx, err := strconv.Atoi(args[1])
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error converting to integer:", err)
					continue
				}

				if idx < 0 || idx >= len(client.Connected) {
					fmt.Fprintln(os.Stderr, "Can't find any peer at", idx)
					continue
				}
				client.Selected = client.Connected[idx]
				fmt.Println("Selected peer:", client.Selected)

			case "/connect":
				if len(args) < 2 {
					continue
				}

				_, rpeer, _ := strings.Cut(args[1], "/p2p/")
				dpeer, _ := peer.Decode(rpeer)
				if slices.Contains(client.Connected, dpeer) {
					fmt.Println("Already connected to this peer!")
					continue
				}

				peer, err := client.Connect(ctx, args[1])
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					continue
				}

				client.Connected = append(client.Connected, peer)
				client.Selected = peer

				fmt.Println("Successfully connected to", peer)

			default:
				fmt.Println("Unknown command. Type /help to see the usage")
			}

		}
	}

}

func printHelp() {
	fmt.Println("Available commands:")
	fmt.Println("  /help                 Show this help message")
	fmt.Println("  /addr                 Show this peer's listening addresses")
	fmt.Println("  /chats                List connected peers")
	fmt.Println("  /chat <index>         Select a connected peer")
	fmt.Println("  /connect <multiaddr>  Connect to a peer")
	fmt.Println("  /quit                 Exit the application")
}

func NewID() string {
    return uuid.NewString()
}

func parseArgs(line string) []string {
	if !strings.HasPrefix(line, "/") {
		return nil
	}

	args := strings.Split(line, " ")

	for i, s := range args {
		args[i] = strings.TrimSpace(s)
	}

	args = slices.DeleteFunc(args, func(s string) bool {
		return s == ""
	})

	return args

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
