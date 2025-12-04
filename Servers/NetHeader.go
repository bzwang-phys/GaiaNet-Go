package Servers

import (
	"fmt"
	"log"
	"net"
)

type NetType byte

const (
	Others NetType = iota
	Command
	CommandResponse
	File
	GaiaNet
	Relay
	Message
	ReverseProxy
)

type NetHeader struct {
	headerLen int
	netType   NetType
}

func (h *NetHeader) ReadHeader(socket net.Conn) NetType {
	h.headerLen = 1
	byts := make([]byte, h.headerLen)
	num, err := socket.Read(byts)
	if err != nil {
		log.Println("Failed in reading NetHeader:", err)
		return Others
	}

	if num == h.headerLen {
		h.netType = NetType(byts[0])
	} else {
		fmt.Println("Failed to read NetHeader.")
	}
	return h.netType
}
