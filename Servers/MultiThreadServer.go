package Servers

import (
	"fmt"
	"log"
	"net"
	"os"

	// "github.com/bzwang-phys/GaiaNetGo/Commander"
)

type MultiThreadServer struct {
	port      int
	BasePath  string
	server    *net.TCPListener
	isRunning bool
}

func NewMultiThreadServer(port int) *MultiThreadServer {
	mts := &MultiThreadServer{
		port:    port,
	}

	dir, err := os.Getwd()
	if err != nil {
	}
	mts.BasePath = dir
	mts.isRunning = true

	return mts
}

func (mts *MultiThreadServer) ServerRun() {
	addr, err := net.ResolveTCPAddr("tcp", fmt.Sprintf(":%d", mts.port))
	if err != nil {
		log.Fatal(err)
	}

	listener, err := net.ListenTCP("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("MultiThreadServer has started at: %d\n", mts.port)

	mts.server = listener
	defer mts.server.Close()

	for mts.isRunning {
		client, err := mts.server.AcceptTCP()
		if err != nil {
			log.Println("Error accepting client in MultiThreadServer:", err)
			continue
		}
		defer client.Close()

		netType := new(NetHeader).ReadHeader(client)

		switch netType {
		case Command:
			// go new(TCPCommandHandler).handle(client)
		case File:
			// go RecvFiles{conn}.Recv()
		case GaiaNet:
			// go RecvFiles{conn}.Recv()
		case ReverseProxy:
			// go RecvFiles{conn}.Recv()
		case Relay:
			// go TcpRelay{conn}.Relay()
		default:
			log.Println("Unknown NetType.")
		}
	}
}

func (mts *MultiThreadServer) stop() {
	mts.isRunning = false
}
