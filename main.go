package main

import (
	"flag"
	"log"

	"github.com/bzwang-phys/GaiaNetGo/GaiaNets"
)

func main() {
	serverType := flag.String("s", "shell", "type of server: server, test, shell")
	configPath := flag.String("c", "./config/net.conf", "Path to config file")
	flag.Parse()
	log.Println("ServerType: ", *serverType)

	var daemonServer GaiaNets.DaemonServer
	daemonServer.Run(*serverType, *configPath)

}
